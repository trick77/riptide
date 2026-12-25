# Setup: Jenkins notification

Have a Jenkins pipeline POST a small JSON payload to riptide at the
end of each build. The endpoint is shared with Tekton and any other CI
(`POST /webhooks/pipeline`) — distinguish your CI via the `source` field.

## Pipeline contract

riptide accepts the following JSON. **All required fields are
mandatory** — without them the metrics break.

```json
{
  "source": "jenkins",
  "pipeline_name": "<env.JOB_NAME>",
  "run_id": "<env.BUILD_NUMBER>",
  "phase": "COMPLETED",
  "status": "<SUCCESS|FAILURE|UNSTABLE|...>",
  "commit_sha": "<env.GIT_COMMIT, omitted when the build has none>",
  "head_sha": "<a PR build's own head, optional; see below>",
  "base_sha": "<the target's tip it was merged onto, with head_sha>",
  "image_ref": "<registry/path/app:tag, optional>",
  "image_refs": ["<registry/path/app:tag, optional>", "<...>"],
  "actor_handle": "<git account Jenkins acts through, optional>",
  "actor_account_kind": "service",
  "build_type": "<release|hotfix|build|..., optional>",
  "started_at": "<ISO 8601 UTC>",
  "agent_started_at": "<ISO 8601 UTC, optional>",
  "finished_at": "<ISO 8601 UTC>"
}
```

The `team` column is populated from the bearer token, not the payload.
Cross-source joins (to Bitbucket / Noergler) use `commit_sha`; per-pipeline
aggregations use `pipeline_name`.

A build that fails before its checkout (no agent pod, a git timeout, no
workspace) has no commit. Send it all the same, without `commit_sha`: it
is a red run, and skipped it would hide exactly the infrastructure
failures. It is never flaky, with nothing to pair it on.

`head_sha` is for PR jobs that build a merge of the PR with its target
branch (Bitbucket Branch Source, "merging the pull request with the
current target branch revision"). `GIT_COMMIT` is then a merge commit
Jenkins made itself: new on every build, so a rerun of unchanged code
looks like new code, and unknown to Bitbucket. Its second parent is the
PR's head, its first the target branch's tip: send them as `head_sha` and
`base_sha` when that first parent is on the target branch. riptide then pairs
a red run with a later green one on the same head and base (flaky runs;
the same head on a moved target is other code) and finds the run's
repository by the head. The shared library below does it.

`actor_handle` is the git-host account Jenkins itself commits and pushes as.
Declaring it (with `actor_account_kind: "service"`) keeps those events out of
human-activity metrics — a CI account can easily author a third of all
repository events, and counted as a person it distorts every per-author view.
riptide stores the declaration instead of guessing from the name.

`build_type` says what kind of build the run was, in the pipeline's own terms
(`release`, `hotfix`, `build`, ...). Send it on `COMPLETED`; riptide stores it
trimmed and lowercased and does not decide which values exist.

`started_at` is the run's own start, identical on every event and every retry
of that run, never the time of sending. It is part of the run's identity: a
second send with another `started_at` is stored and counted as another run.

`agent_started_at` is when the run got its build agent. `started_at`
(`currentBuild.startTimeInMillis`) is when Jenkins started the run, before it
waited for one; on a busy Kubernetes cloud that wait for an agent pod can be
most of a run's duration, and it says nothing about the build. Take the time
as the first thing inside `node { ... }` and send it on `STARTED`, on
`COMPLETED` too where the value is still at hand (a `COMPLETED` without it
takes the run's `STARTED` value); the build section then shows the wait
apart from the build. Optional: without it a run's duration stays one number, wait included.

`image_ref` / `image_refs` are optional but send them whenever the run publishes an image: they are
the only reliable link from an Argo CD deploy back to the commit, because
`argocd_events.revision` is the GitOps-repo SHA and image tags are versions
rather than SHAs. Send the **full** reference, exactly as pushed
(`registry.example.com/team/app:2.0.41`), so it matches the strings Argo CD
reports. See [Correlating deploys back to commits](correlating-deploys-to-commits.md).

A run that pushes several images (a monorepo building three apps, a
multi-module service) sends them all in `image_refs`, in the same event. Never
one event per image: riptide counts runs, so each extra event would count as
another build and add its duration to CI time again. Both fields may be sent;
riptide merges them.

Report an image once it is pushed, whatever the run's final status: an
UNSTABLE run, or one that fails in a later step, still published what Argo CD
may deploy. Report it on `COMPLETED` only, never on `STARTED`, when nothing is
pushed yet.

## Per-team token

Each team has its own bearer (the platform team hands it out — see
`docs/onboarding-a-team.md`). Use the team's **`jenkins`** entry from
`team-keys.json` — the same key authenticates Tekton's `EventListener`
since both share `/webhooks/pipeline`. ArgoCD / Bitbucket keys are
rejected here (strict source binding).

For shared Jenkins instances, scope each folder's `RIPTIDE_TOKEN`
credential to that folder so jobs see only their team's token. The token
identifies the team; do not share across teams.

## Recommended: use the shared-library helper

If your team already runs a Jenkins shared library, copy
`docs/jenkins/DbRiptide.groovy` into it as **`vars/dbRiptide.groovy`** (lower
case d: Jenkins names the variable after the file), edit `COLLECTOR_URLS` to
point at your real test/prod riptide hostnames and call `notifyCompleted`
from `post.always`:

```groovy
post {
    always {
        script {
            // stage: 'prod' is the default; pass `stage: 'test'` to route
            // to a non-prod collector, or `collectorUrl: '…'` for a one-off.
            dbRiptide.notifyCompleted([:])
        }
    }
}
```

The helper handles HMAC plumbing, `currentBuild.result` snapshot/restore,
the wall-clock timeout, FlowInterruptedException-vs-Throwable split,
ABORTED-vs-FAILURE status mapping, lazy `commit_sha` resolution (kept from
STARTED for COMPLETED, sent without when there is none) and a PR merge
build's `head_sha`.
Prefer this over the inline snippet below — the inline form is for
teams without a shared library.

## Jenkinsfile snippet (inline, no shared library)

Requires the **HTTP Request** plugin and a `Secret text` credential named
`RIPTIDE_TOKEN` containing **your team's** raw bearer token.

```groovy
// Notification is best-effort: a slow or unavailable riptide must
// NEVER fail the build. We bound the call with `timeout`, swallow exceptions
// (not an abort of the build), and accept any HTTP status (we just log it).
def riptideNotify(String phase) {
    def started = currentBuild.startTimeInMillis
    def finished = System.currentTimeMillis()
    def body = [
        source: 'jenkins',
        pipeline_name: env.JOB_NAME,
        run_id: env.BUILD_NUMBER,
        phase: phase,
        status: currentBuild.currentResult ?: 'SUCCESS',
        commit_sha: env.GIT_COMMIT,
        // Full references of the images this run pushed, COMPLETED only: on
        // STARTED nothing is pushed yet. RIPTIDE_IMAGE_REFS holds several,
        // whitespace-separated; RIPTIDE_IMAGE_REF (one) still works. Links
        // the deploy back to this build — Argo CD reports the same strings.
        image_refs: phase == 'COMPLETED'
            ? "${env.RIPTIDE_IMAGE_REFS ?: ''} ${env.RIPTIDE_IMAGE_REF ?: ''}".tokenize().unique()
            : [],
        // The git account Jenkins acts through, so its pushes and merges
        // don't count as human activity.
        actor_handle: env.RIPTIDE_ACTOR_HANDLE ?: null,
        actor_account_kind: 'service',
        started_at: new Date(started).format("yyyy-MM-dd'T'HH:mm:ss'Z'", TimeZone.getTimeZone('UTC')),
        finished_at: phase == 'COMPLETED'
            ? new Date(finished).format("yyyy-MM-dd'T'HH:mm:ss'Z'", TimeZone.getTimeZone('UTC'))
            : null,
    ]
    try {
        // Hard wall-clock ceiling so a hung connection can't drag the build.
        timeout(time: 15, unit: 'SECONDS') {
            withCredentials([string(credentialsId: 'RIPTIDE_TOKEN', variable: 'TOKEN')]) {
                def url = 'https://riptide.example.com/webhooks/pipeline'
                def resp = httpRequest(
                    httpMode: 'POST',
                    url: url,
                    customHeaders: [[name: 'Authorization', value: "Bearer ${TOKEN}"]],
                    contentType: 'APPLICATION_JSON',
                    requestBody: groovy.json.JsonOutput.toJson(body),
                    timeout: 10,                   // HTTP Request plugin: per-request seconds
                    quiet: true,                   // keep build log clean
                    validResponseCodes: '100:599', // accept any status; we just log it
                    consoleLogResponseBody: false,
                )
                if (resp.status >= 200 && resp.status < 300) {
                    echo "riptide-notify: OK (http=${resp.status})"
                } else {
                    // Reached the server but it returned an error status.
                    // Single-string echo so the [Pipeline] echo step marker
                    // appears once, not five times.
                    echo([
                        '!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!',
                        '!! WARNING: RIPTIDE REJECTED THE EVENT                      !!',
                        "http=${resp.status}  url=${url}",
                        '!! build result is UNAFFECTED — this is best-effort         !!',
                        '!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!',
                    ].join('\n'))
                }
            }
        }
    } catch (org.jenkinsci.plugins.workflow.steps.FlowInterruptedException e) {
        // Our timeout() fires only after its full 15 s. Interrupted earlier, it
        // was the user's abort or a timeout around the build: pass it on.
        if (System.currentTimeMillis() - finished < 15 * 1000L) {
            throw e
        }
        // riptide did not respond in time. Do NOT rethrow: that would
        // propagate the abort and fail the build.
        echo([
            '!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!',
            '!! WARNING: RIPTIDE UNREACHABLE                             !!',
            '!! reason=wall-clock timeout (no response in 15s)           !!',
            '!! build result is UNAFFECTED — this is best-effort         !!',
            '!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!',
        ].join('\n'))
    } catch (Throwable t) {
        // Connection refused, DNS failure, TLS error, plugin error, etc.
        echo([
            '!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!',
            '!! WARNING: RIPTIDE UNREACHABLE                             !!',
            "reason=${t.class.simpleName}: ${t.message}",
            '!! build result is UNAFFECTED — this is best-effort         !!',
            '!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!',
        ].join('\n'))
    }
}

pipeline {
    agent any
    stages {
        stage('Build') { steps { echo 'build' } }
    }
    post {
        // Snapshot the build result before notify and restore it afterwards as
        // belt-and-suspenders: notify must never demote a SUCCESS build.
        always {
            script {
                def preResult = currentBuild.result
                riptideNotify('COMPLETED')
                // Guard `preResult != null` — Jenkins refuses
                // `currentBuild.result = null`, you cannot un-fail a
                // build mid-flight.
                if (currentBuild.result != preResult && preResult != null) {
                    currentBuild.result = preResult
                }
            }
        }
    }
}
```

## Verify

```sql
SELECT delivery_id, source, pipeline_name, run_id, phase, status,
       duration_seconds, team
FROM pipeline_events
WHERE source = 'jenkins' AND pipeline_name = '<job>'
ORDER BY created_at DESC
LIMIT 5;
```
