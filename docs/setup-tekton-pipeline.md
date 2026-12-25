# Setup: Tekton (OpenShift Pipelines) notification

Have a Tekton `Pipeline` POST a small JSON payload to riptide at the
end of each `PipelineRun`. The endpoint is shared with Jenkins and any other
CI (`POST /webhooks/pipeline`) — Tekton callers identify themselves via
`"source": "tekton"`.

## Approach

Add a **`finally:` task** to your Pipeline that always runs (regardless of
prior task success/failure) and POSTs the riptide payload. This is the
idiomatic Tekton way to do post-run notifications without coupling to Tekton
Triggers or CloudEvents.

## 1) The notify Task

`tekton/tasks/riptide-notify.yaml`:

```yaml
apiVersion: tekton.dev/v1
kind: Task
metadata:
  name: riptide-notify
spec:
  params:
    - name: pipeline-name
      description: Tekton Pipeline metadata.name
    - name: run-id
      description: PipelineRun metadata.name
    - name: aggregate-status
      description: $(tasks.status) from the calling Pipeline (Succeeded/Failed/Completed)
    - name: commit-sha
      description: git SHA built / deployed
    - name: image-ref
      description: >-
        full references of the images this run published
        (registry/path/app:tag), whitespace-separated when it pushed several, or ""
        if it published none. Sent as image_refs in one event per run. Links
        the Argo CD deploy back to this build; see
        docs/correlating-deploys-to-commits.md
      default: ""
    - name: riptide-url
      default: https://riptide.example.com/webhooks/pipeline
  steps:
    - name: post
      image: registry.access.redhat.com/ubi9/ubi-minimal:latest
      env:
        - name: RIPTIDE_TOKEN
          valueFrom:
            secretKeyRef:
              name: riptide-token
              key: token
      script: |
        #!/bin/sh
        # Notification is best-effort: a slow or unavailable riptide
        # must NEVER fail the PipelineRun. We deliberately do not `set -e` and
        # exit 0 at the end regardless of the curl outcome.
        set -u
        # jq only: the image has curl (curl-minimal), and asking for the full
        # curl conflicts with it and fails the whole install.
        microdnf install -y --nodocs jq >/dev/null 2>&1 || {
          echo "riptide-notify: could not install jq, skipping"; exit 0; }
        # The run's own start, identical on every retry, never the time of
        # sending: another value counts as another run. Tekton has no variable
        # for it, so it is read off the PipelineRun.
        SA=/var/run/secrets/kubernetes.io/serviceaccount
        RUNS="https://kubernetes.default.svc/apis/tekton.dev/v1/namespaces/$(cat $SA/namespace)/pipelineruns"
        STARTED_AT=$(curl -sS --connect-timeout 3 --max-time 5 --cacert $SA/ca.crt \
          -H "Authorization: Bearer $(cat $SA/token)" "$RUNS/$(params.run-id)" \
          | jq -r '.status.startTime // empty')
        [ -n "$STARTED_AT" ] || {
          echo "riptide-notify: cannot read the PipelineRun's startTime (may its service account get pipelineruns?), skipping"
          exit 0; }
        # No completionTime yet: the run is not complete while this task runs.
        FINISHED_AT=$(date -u +%Y-%m-%dT%H:%M:%SZ)
        # Tekton's $(tasks.status) is one of: Succeeded, Failed, Completed, None
        STATUS="$(params.aggregate-status)"
        BODY=$(jq -n \
          --arg src "tekton" \
          --arg pn "$(params.pipeline-name)" \
          --arg rid "$(params.run-id)" \
          --arg phase "COMPLETED" \
          --arg st "$STATUS" \
          --arg sha "$(params.commit-sha)" \
          --arg img "$(params.image-ref)" \
          --arg sa "$STARTED_AT" \
          --arg fa "$FINISHED_AT" \
          '{source:$src, pipeline_name:$pn, run_id:$rid, phase:$phase,
            status:$st, commit_sha:$sha, started_at:$sa, finished_at:$fa}
           + ([$img | splits("\\s+")] | map(select(. != "")) as $imgs
              | if $imgs == [] then {} else {image_refs:$imgs} end)')
        # --connect-timeout caps TCP/TLS handshake; --max-time caps the full
        # request. One quick retry handles transient blips. Any non-2xx is
        # logged and ignored — the PipelineRun result is unaffected.
        HTTP_CODE=$(curl -sS -o /tmp/riptide.out -w '%{http_code}' \
          --connect-timeout 3 --max-time 10 --retry 1 --retry-delay 1 \
          -X POST "$(params.riptide-url)" \
          -H "Authorization: Bearer ${RIPTIDE_TOKEN}" \
          -H "Content-Type: application/json" \
          --data "$BODY") || HTTP_CODE="000"
        case "$HTTP_CODE" in
          2*) echo "riptide-notify: OK (http=${HTTP_CODE})" ;;
          000)
              # Connect/timeout/DNS — we never reached riptide.
              echo "!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!"
              echo "!! WARNING: RIPTIDE UNREACHABLE                             !!"
              echo "!! url=$(params.riptide-url)"
              echo "!! reason=connect/timeout/DNS (curl exit non-zero, http=000)!!"
              echo "!! pipeline result is UNAFFECTED — this is best-effort      !!"
              echo "!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!"
              ;;
          *)
              # Reached the server but it returned an error status.
              echo "!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!"
              echo "!! WARNING: RIPTIDE REJECTED THE EVENT                      !!"
              echo "!! http=${HTTP_CODE}  url=$(params.riptide-url)"
              echo "!! body (first 500 bytes):"
              head -c 500 /tmp/riptide.out 2>/dev/null || true; echo
              echo "!! pipeline result is UNAFFECTED — this is best-effort      !!"
              echo "!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!"
              ;;
        esac
        exit 0
```

## 2) Wire it into your Pipeline

In any Pipeline you want measured, add a `finally:` block:

```yaml
apiVersion: tekton.dev/v1
kind: Pipeline
metadata:
  name: payments-api-deploy
spec:
  params:
    - name: commit-sha
    # The image reference this run publishes. A Pipeline param, deliberately
    # not `$(tasks.build.results.image-ref)`: Tekton *skips* a finally task
    # that consumes an uninitialized result, so a failed build would stop
    # notifying riptide altogether — losing exactly the rows the build
    # success-rate metric needs.
    - name: image-ref
      default: ""
  tasks:
    - name: build
      taskRef: { name: build }
      params:
        - name: commit-sha
          value: $(params.commit-sha)
    - name: deploy
      runAfter: [build]
      taskRef: { name: deploy }
  finally:
    - name: notify-riptide
      taskRef: { name: riptide-notify }
      # Hard ceiling so a hung pod can never delay the PipelineRun.
      # curl budget is ~26s (5s for the start, twice 10s and 1s between for
      # the event); 60s adds headroom for pod startup and the jq install.
      timeout: "60s"
      params:
        - name: pipeline-name
          value: $(context.pipeline.name)
        - name: run-id
          value: $(context.pipelineRun.name)
        - name: aggregate-status
          value: $(tasks.status)
        - name: commit-sha
          value: $(params.commit-sha)
        - name: image-ref
          value: $(params.image-ref)
```

The notify task reads the run's start from the Kubernetes API, as the
PipelineRun's service account: it needs `get` on `pipelineruns` in its
namespace. OpenShift Pipelines' `pipeline` account usually has it (role
`edit`); any other account gets it with:

```bash
oc -n <pipeline-namespace> create role riptide-notify \
  --verb=get --resource=pipelineruns.tekton.dev
oc -n <pipeline-namespace> create rolebinding riptide-notify \
  --role=riptide-notify --serviceaccount=<pipeline-namespace>:<service-account>
```

## 3) Provide the team's bearer token Secret

Each team has its own bearer (the platform team hands it out — see
`docs/onboarding-a-team.md`). Use the team's **`jenkins`** entry from
`team-keys.json` — the same key covers `/webhooks/pipeline` for both
Jenkins and Tekton. ArgoCD / Bitbucket keys are rejected here (strict
source binding). Create a Secret per team in their pipeline namespace:

```bash
oc -n <pipeline-namespace> create secret generic riptide-token \
  --from-literal=token='<RAW_TOKEN_FOR_THIS_TEAM>'
```

The token identifies the team to riptide; do not share across teams.

## Verify

```sql
SELECT delivery_id, source, pipeline_name, run_id, status, duration_seconds,
       team
FROM pipeline_events
WHERE source = 'tekton' AND pipeline_name = '<your pipeline>'
ORDER BY created_at DESC
LIMIT 5;
```

## Why a `finally` task and not Tekton Triggers / CloudEvents?

`finally:` runs once per `PipelineRun` regardless of upstream failures, with
the data we want in reach (`$(tasks.status)`, the PipelineRun by its name).
Tekton CloudEvents would force riptide to learn the CloudEvents envelope; the
`finally` approach keeps the wire format identical to Jenkins so the same
endpoint serves both.
