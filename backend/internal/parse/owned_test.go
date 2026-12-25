package parse

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func validationTypes(t *testing.T, err error) map[string]string {
	t.Helper()
	var ve *ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("error %v is not a ValidationError", err)
	}
	out := map[string]string{}
	for _, fe := range ve.Errors {
		out[strings.Join(fe.Loc, ".")] = fe.Type
	}
	return out
}

func expectInvalid(t *testing.T, err error, loc, typ string) {
	t.Helper()
	if err == nil {
		t.Fatalf("accepted; want %s at %s", typ, loc)
	}
	got := validationTypes(t, err)
	if got[loc] != typ {
		t.Fatalf("errors = %v; want %s at %s", got, typ, loc)
	}
}

// --- pipeline ----------------------------------------------------------------

func TestPipelineJenkins(t *testing.T) {
	raw := encode(t, fixture(t, "pipeline_jenkins_completed.json"))
	d, err := Pipeline(raw, "checkout")
	if err != nil {
		t.Fatal(err)
	}
	if d.DeliveryID != "checkout#jenkins#payments-api-deploy#1234#2026-04-28T10:05:00Z#COMPLETED" || d.Source != "jenkins" || str(d.Status) != "SUCCESS" {
		t.Errorf("draft = %+v", d)
	}
	if !d.OccurredAt.Equal(*d.FinishedAt) || d.FinishedAt.Sub(d.StartedAt) != 210*time.Second {
		t.Errorf("times = %v %v %v", d.StartedAt, d.FinishedAt, d.OccurredAt)
	}
	if d.ActorHandle != nil || d.ActorAccountKind != nil || d.ImageRefs == nil || len(d.ImageRefs) != 0 {
		t.Errorf("optional fields = %+v", d)
	}
	if string(d.Payload) != string(raw) {
		t.Error("payload is not the raw body")
	}
}

func TestPipelineFields(t *testing.T) {
	base := func() map[string]any { return fixture(t, "pipeline_jenkins_completed.json") }
	t.Run("image ref and actor declaration", func(t *testing.T) {
		b := base()
		b["image_ref"] = "  registry.example.com/acme/payments-api:2.0.41 "
		b["actor_handle"] = "ci-service"
		d, err := Pipeline(encode(t, b), "checkout")
		if err != nil {
			t.Fatal(err)
		}
		if strings.Join(d.ImageRefs, ",") != "registry.example.com/acme/payments-api:2.0.41" || str(d.ActorHandle) != "ci-service" || str(d.ActorAccountKind) != "service" {
			t.Errorf("draft = %+v", d)
		}
	})
	t.Run("image refs merged with image ref, trimmed, deduplicated", func(t *testing.T) {
		b := base()
		b["image_ref"] = "reg/acme/ui:1.0"
		b["image_refs"] = []any{" reg/acme/admin-ui:1.0 ", "reg/acme/ui:1.0", "", "  ", "reg/acme/portal-ui:1.0", "reg/acme/admin-ui:1.0"}
		d, err := Pipeline(encode(t, b), "checkout")
		if err != nil {
			t.Fatal(err)
		}
		if got := strings.Join(d.ImageRefs, ","); got != "reg/acme/ui:1.0,reg/acme/admin-ui:1.0,reg/acme/portal-ui:1.0" {
			t.Errorf("image refs = %s", got)
		}
	})
	t.Run("null image refs is absent", func(t *testing.T) {
		b := base()
		b["image_refs"] = nil
		d, err := Pipeline(encode(t, b), "checkout")
		if err != nil || len(d.ImageRefs) != 0 {
			t.Errorf("image refs = %v, %v", d, err)
		}
	})
	t.Run("whitespace kind is the default", func(t *testing.T) {
		b := base()
		b["actor_handle"] = "ci"
		b["actor_account_kind"] = "  "
		d, err := Pipeline(encode(t, b), "checkout")
		if err != nil || str(d.ActorAccountKind) != "service" {
			t.Errorf("kind = %s, %v", str(d.ActorAccountKind), err)
		}
	})
	t.Run("declared kind kept", func(t *testing.T) {
		b := base()
		b["actor_handle"] = "renovate"
		b["actor_account_kind"] = "bot"
		d, _ := Pipeline(encode(t, b), "checkout")
		if str(d.ActorAccountKind) != "bot" {
			t.Errorf("kind = %s", str(d.ActorAccountKind))
		}
	})
	t.Run("empty strings are absent", func(t *testing.T) {
		b := base()
		b["image_ref"] = ""
		b["image_refs"] = []any{}
		b["actor_handle"] = "   "
		b["actor_account_kind"] = ""
		b["status"] = ""
		b["finished_at"] = ""
		d, err := Pipeline(encode(t, b), "checkout")
		if err != nil {
			t.Fatal(err)
		}
		if len(d.ImageRefs) != 0 || d.ActorHandle != nil || d.ActorAccountKind != nil || d.Status != nil || d.FinishedAt != nil {
			t.Errorf("draft = %+v", d)
		}
		if !d.OccurredAt.Equal(d.StartedAt) {
			t.Error("occurred_at should fall back to started_at")
		}
	})
	t.Run("commit sha lowercased, naive time is UTC", func(t *testing.T) {
		b := base()
		b["commit_sha"] = "ABC1234567890ABC"
		b["started_at"] = "2026-04-28T10:05:00"
		b["finished_at"] = "2026-04-28T10:06:00"
		d, err := Pipeline(encode(t, b), "checkout")
		if err != nil {
			t.Fatal(err)
		}
		if str(d.CommitSHA) != "abc1234567890abc" || !d.StartedAt.Equal(time.Date(2026, 4, 28, 10, 5, 0, 0, time.UTC)) {
			t.Errorf("draft = %+v", d)
		}
	})
	t.Run("no commit is a run all the same, head sha lowercased", func(t *testing.T) {
		for _, v := range []any{nil, ""} {
			b := base()
			b["commit_sha"] = v
			d, err := Pipeline(encode(t, b), "checkout")
			if err != nil || d.CommitSHA != nil || d.HeadSHA != nil {
				t.Errorf("%q: draft = %+v, %v", v, d, err)
			}
		}
		b := base()
		delete(b, "commit_sha")
		if d, err := Pipeline(encode(t, b), "checkout"); err != nil || d.CommitSHA != nil {
			t.Errorf("absent: draft = %+v, %v", d, err)
		}
		b = base()
		b["head_sha"], b["base_sha"] = "DEF4567890ABC", "  "
		if d, err := Pipeline(encode(t, b), "checkout"); err != nil || str(d.HeadSHA) != "def4567890abc" || d.BaseSHA != nil {
			t.Errorf("head sha = %q, base %v, %v", str(d.HeadSHA), d.BaseSHA, err)
		}
		b["base_sha"] = "AAA1111\n"
		if d, err := Pipeline(encode(t, b), "checkout"); err != nil || str(d.BaseSHA) != "aaa1111" {
			t.Errorf("base sha = %q, %v", str(d.BaseSHA), err)
		}
		// Seven characters only with the whitespace: too short.
		b["base_sha"] = "  abc12  "
		_, err := Pipeline(encode(t, b), "checkout")
		expectInvalid(t, err, "body.base_sha", "string_too_short")
	})
	t.Run("epoch seconds and milliseconds", func(t *testing.T) {
		b := base()
		b["started_at"] = 1777370700
		b["finished_at"] = 1777370760000
		d, err := Pipeline(encode(t, b), "checkout")
		if err != nil {
			t.Fatal(err)
		}
		if d.FinishedAt.Sub(d.StartedAt) != time.Minute {
			t.Errorf("times = %v %v", d.StartedAt, d.FinishedAt)
		}
	})
	t.Run("build type trimmed and lowercased", func(t *testing.T) {
		b := base()
		b["build_type"] = "  Release "
		d, err := Pipeline(encode(t, b), "checkout")
		if err != nil || str(d.BuildType) != "release" {
			t.Errorf("build type = %q, %v", str(d.BuildType), err)
		}
	})
	t.Run("blank or absent build type is nil", func(t *testing.T) {
		for _, v := range []any{"", "   ", nil} {
			b := base()
			b["build_type"] = v
			d, err := Pipeline(encode(t, b), "checkout")
			if err != nil || d.BuildType != nil {
				t.Errorf("%q: build type = %v, %v", v, d.BuildType, err)
			}
		}
		d, err := Pipeline(encode(t, base()), "checkout")
		if err != nil || d.BuildType != nil {
			t.Errorf("absent: build type = %v, %v", d.BuildType, err)
		}
	})
	t.Run("agent started at read, blank or absent is nil", func(t *testing.T) {
		b := base()
		b["agent_started_at"] = "2026-04-28T10:05:30"
		d, err := Pipeline(encode(t, b), "checkout")
		if err != nil || d.AgentStartedAt == nil || !d.AgentStartedAt.Equal(time.Date(2026, 4, 28, 10, 5, 30, 0, time.UTC)) {
			t.Errorf("agent started at = %v, %v", d.AgentStartedAt, err)
		}
		for _, v := range []any{"", nil} {
			b := base()
			b["agent_started_at"] = v
			d, err := Pipeline(encode(t, b), "checkout")
			if err != nil || d.AgentStartedAt != nil {
				t.Errorf("%q: agent started at = %v, %v", v, d.AgentStartedAt, err)
			}
		}
		if d, err := Pipeline(encode(t, base()), "checkout"); err != nil || d.AgentStartedAt != nil {
			t.Errorf("absent: agent started at = %v, %v", d.AgentStartedAt, err)
		}
	})
	t.Run("extra fields allowed", func(t *testing.T) {
		b := base()
		b["build_url"] = "https://jenkins/job/1"
		if _, err := Pipeline(encode(t, b), "checkout"); err != nil {
			t.Fatal(err)
		}
	})
	for _, c := range []struct {
		name, loc, typ string
		mutate         func(map[string]any)
	}{
		{"missing pipeline_name", "body.pipeline_name", "missing", func(b map[string]any) { delete(b, "pipeline_name") }},
		{"null source", "body.source", "missing", func(b map[string]any) { b["source"] = nil }},
		{"empty run_id", "body.run_id", "string_too_short", func(b map[string]any) { b["run_id"] = "" }},
		{"short commit sha", "body.commit_sha", "string_too_short", func(b map[string]any) { b["commit_sha"] = "abc" }},
		{"short head sha", "body.head_sha", "string_too_short", func(b map[string]any) { b["head_sha"] = "abc" }},
		{"short base sha", "body.base_sha", "string_too_short", func(b map[string]any) { b["base_sha"] = "abc" }},
		{"numeric commit sha", "body.commit_sha", "string_type", func(b map[string]any) { b["commit_sha"] = 1234567 }},
		{"numeric phase", "body.phase", "string_type", func(b map[string]any) { b["phase"] = 3 }},
		{"bad kind", "body.actor_account_kind", "literal_error", func(b map[string]any) { b["actor_account_kind"] = "robot" }},
		{"image refs not a list", "body.image_refs", "list_type", func(b map[string]any) { b["image_refs"] = "reg/acme/ui:1.0" }},
		{"image refs entry not a string", "body.image_refs.1", "string_type", func(b map[string]any) { b["image_refs"] = []any{"reg/acme/ui:1.0", 3} }},
		{"numeric build type", "body.build_type", "string_type", func(b map[string]any) { b["build_type"] = 3 }},
		{"missing started_at", "body.started_at", "missing", func(b map[string]any) { delete(b, "started_at") }},
		{"bad started_at", "body.started_at", "datetime_from_date_parsing", func(b map[string]any) { b["started_at"] = "yesterday" }},
		{"bool started_at", "body.started_at", "datetime_type", func(b map[string]any) { b["started_at"] = true }},
		{"bad agent_started_at", "body.agent_started_at", "datetime_from_date_parsing", func(b map[string]any) { b["agent_started_at"] = "soon" }},
	} {
		t.Run(c.name, func(t *testing.T) {
			b := base()
			c.mutate(b)
			_, err := Pipeline(encode(t, b), "checkout")
			expectInvalid(t, err, c.loc, c.typ)
		})
	}
	t.Run("all errors reported at once", func(t *testing.T) {
		// commit_sha is optional: a run without a checkout still counts.
		_, err := Pipeline([]byte(`{}`), "checkout")
		if got := validationTypes(t, err); len(got) != 5 {
			t.Errorf("errors = %v", got)
		}
	})
	t.Run("not an object", func(t *testing.T) {
		_, err := Pipeline([]byte(`[1]`), "checkout")
		expectInvalid(t, err, "body", "model_attributes_type")
		_, err = Pipeline([]byte(`{bad`), "checkout")
		expectInvalid(t, err, "body", "json_invalid")
		_, err = Pipeline([]byte(`{"source":"x"}}`), "checkout")
		expectInvalid(t, err, "body", "json_invalid")
		_, err = Pipeline([]byte("{\"source\":\"\xff\"}"), "checkout")
		expectInvalid(t, err, "body", "json_invalid")
		_, err = Pipeline([]byte(`{"source":"\u0000"}`), "checkout")
		expectInvalid(t, err, "body", "json_invalid")
		_, err = Pipeline([]byte(`null`), "checkout")
		expectInvalid(t, err, "body", "model_attributes_type")
	})
}

// One run keeps one key per phase however its start is written; another start
// or another team is another run.
func TestPipelineDeliveryID(t *testing.T) {
	id := func(team, phase string, startedAt any) string {
		t.Helper()
		b := fixture(t, "pipeline_jenkins_completed.json")
		b["phase"], b["started_at"] = phase, startedAt
		delete(b, "finished_at")
		d, err := Pipeline(encode(t, b), team)
		if err != nil {
			t.Fatal(err)
		}
		return d.DeliveryID
	}
	const key = "checkout#jenkins#payments-api-deploy#1234#2026-04-28T10:05:00Z#COMPLETED"
	for _, startedAt := range []any{
		"2026-04-28T10:05:00Z", "2026-04-28T10:05:00", "2026-04-28 10:05:00.000Z",
		"2026-04-28T12:05:00+02:00", "2026-04-28T05:05:00.0-0500", 1777370700, 1777370700000,
	} {
		if got := id("checkout", "COMPLETED", startedAt); got != key {
			t.Errorf("started_at %v: key = %q", startedAt, got)
		}
	}
	const fraction = "checkout#jenkins#payments-api-deploy#1234#2026-04-28T10:05:00.25Z#COMPLETED"
	for _, startedAt := range []any{"2026-04-28T10:05:00.25Z", "2026-04-28T12:05:00.250000+02:00", 1777370700250} {
		if got := id("checkout", "COMPLETED", startedAt); got != fraction {
			t.Errorf("started_at %v: key = %q", startedAt, got)
		}
	}
	for name, got := range map[string]string{
		"another start": id("checkout", "COMPLETED", "2026-04-29T10:05:00Z"),
		"another team":  id("platform", "COMPLETED", "2026-04-28T10:05:00Z"),
		"another phase": id("checkout", "STARTED", "2026-04-28T10:05:00Z"),
	} {
		if got == key {
			t.Errorf("%s: same key %q", name, got)
		}
	}
}

// --- argocd ------------------------------------------------------------------

func TestArgoCD(t *testing.T) {
	base := func() map[string]any { return fixture(t, "argocd_synced.json") }
	t.Run("synced", func(t *testing.T) {
		raw := encode(t, base())
		d, err := ArgoCD(raw, fixedNow)
		if err != nil {
			t.Fatal(err)
		}
		if d.DeliveryID != "payments-api-prod#abc1234567890abc1234567890abc1234567890a#2026-04-28T10:09:00+00:00#Succeeded" {
			t.Errorf("delivery id = %q", d.DeliveryID)
		}
		if str(d.Environment) != "prod" || str(d.DestinationNamespace) != "payments-prod" || !d.OccurredAt.Equal(*d.FinishedAt) {
			t.Errorf("draft = %+v", d)
		}
	})
	t.Run("uppercase revision lowercased", func(t *testing.T) {
		b := base()
		b["revision"] = "ABCDEF1234567"
		d, _ := ArgoCD(encode(t, b), fixedNow)
		if d.Revision != "abcdef1234567" {
			t.Errorf("revision = %q", d.Revision)
		}
	})
	t.Run("no namespace, no environment", func(t *testing.T) {
		b := base()
		delete(b, "destination_namespace")
		d, _ := ArgoCD(encode(t, b), fixedNow)
		if d.DestinationNamespace != nil || d.Environment != nil {
			t.Errorf("draft = %+v", d)
		}
	})
	t.Run("namespace without suffix stored, environment null", func(t *testing.T) {
		b := base()
		b["destination_namespace"] = " payments "
		d, _ := ArgoCD(encode(t, b), fixedNow)
		if str(d.DestinationNamespace) != "payments" || d.Environment != nil {
			t.Errorf("draft = %+v", d)
		}
	})
	t.Run("running sync renders finished_at empty", func(t *testing.T) {
		b := base()
		b["operation_phase"] = "Running"
		b["finished_at"] = ""
		b["sync_status"] = ""
		d, err := ArgoCD(encode(t, b), fixedNow)
		if err != nil {
			t.Fatal(err)
		}
		if d.FinishedAt != nil || d.SyncStatus != nil || !d.OccurredAt.Equal(*d.StartedAt) {
			t.Errorf("draft = %+v", d)
		}
	})
	t.Run("no timestamps: now, and unknown in the key", func(t *testing.T) {
		b := base()
		delete(b, "started_at")
		delete(b, "finished_at")
		delete(b, "operation_phase")
		d, _ := ArgoCD(encode(t, b), fixedNow)
		if !d.OccurredAt.Equal(fixedNow) || !strings.HasSuffix(d.DeliveryID, "#unknown#unknown") {
			t.Errorf("draft = %+v", d)
		}
	})
	t.Run("empty images allowed", func(t *testing.T) {
		b := base()
		b["images"] = []any{}
		if _, err := ArgoCD(encode(t, b), fixedNow); err != nil {
			t.Fatal(err)
		}
	})
	for _, c := range []struct {
		name, loc, typ string
		mutate         func(map[string]any)
	}{
		{"missing revision", "body.revision", "missing", func(b map[string]any) { delete(b, "revision") }},
		{"short revision", "body.revision", "string_too_short", func(b map[string]any) { b["revision"] = "abc" }},
		{"missing images", "body.images", "missing", func(b map[string]any) { delete(b, "images") }},
		{"images not a list", "body.images", "list_type", func(b map[string]any) { b["images"] = "x" }},
		{"image not a string", "body.images.0", "string_type", func(b map[string]any) { b["images"] = []any{1} }},
		{"empty app", "body.app_name", "string_too_short", func(b map[string]any) { b["app_name"] = "" }},
	} {
		t.Run(c.name, func(t *testing.T) {
			b := base()
			c.mutate(b)
			_, err := ArgoCD(encode(t, b), fixedNow)
			expectInvalid(t, err, c.loc, c.typ)
		})
	}
	t.Run("not an object", func(t *testing.T) {
		_, err := ArgoCD([]byte(`"x"`), fixedNow)
		expectInvalid(t, err, "body", "model_attributes_type")
	})
}

// --- noergler ----------------------------------------------------------------

func TestNoerglerPRCompleted(t *testing.T) {
	base := func() map[string]any { return fixture(t, "noergler_pr_completed_merged.json") }
	t.Run("merged", func(t *testing.T) {
		d, err := Noergler(encode(t, base()))
		if err != nil {
			t.Fatal(err)
		}
		if d.DeliveryID != "pr_completed#proj/payments-api#42#merged" || d.PRKey != "proj/payments-api#42" || str(d.Repo) != "acme/payments-api" {
			t.Errorf("draft = %+v", d)
		}
		if str(d.CommitSHA) != "abc1234567890abc1234567890abc1234567890a" || str(d.MergeCommitSHA) != "def4567890abc1234567890abc1234567890abcd" {
			t.Errorf("shas = %s %s", str(d.CommitSHA), str(d.MergeCommitSHA))
		}
		if *d.LinesAdded != 320 || *d.TotalRuns != 3 || *d.PromptTokens != 38420 || str(d.CostUSD) != "0.382100" || d.ModelsUsed[0] != "gpt-4o-2024-08-06" {
			t.Errorf("draft = %+v", d)
		}
		if !d.OccurredAt.Equal(time.Date(2026, 4, 29, 18, 42, 0, 0, time.UTC)) || d.FirstReviewAt == nil {
			t.Errorf("times = %v %v", d.OccurredAt, d.FirstReviewAt)
		}
		if d.ReviewerHandle != nil || d.ReviewerAccountKind != nil || d.FindingID != nil {
			t.Errorf("draft = %+v", d)
		}
	})
	t.Run("declined and deleted", func(t *testing.T) {
		for _, f := range []string{"noergler_pr_completed_declined.json", "noergler_pr_completed_deleted.json"} {
			d, err := Noergler(encode(t, fixture(t, f)))
			if err != nil {
				t.Fatalf("%s: %v", f, err)
			}
			if d.MergeCommitSHA != nil || !strings.HasSuffix(d.DeliveryID, "#"+*d.Outcome) {
				t.Errorf("%s: %+v", f, d)
			}
		}
	})
	t.Run("naive closed_at is UTC", func(t *testing.T) {
		b := base()
		b["closed_at"] = "2026-04-29T18:42:00"
		d, _ := Noergler(encode(t, b))
		if !d.OccurredAt.Equal(time.Date(2026, 4, 29, 18, 42, 0, 0, time.UTC)) {
			t.Errorf("closed = %v", d.OccurredAt)
		}
	})
	t.Run("reviewer handle, case preserved, kind default bot", func(t *testing.T) {
		b := base()
		b["reviewer_handle"] = " Rop "
		d, _ := Noergler(encode(t, b))
		if str(d.ReviewerHandle) != "Rop" || str(d.ReviewerAccountKind) != "bot" {
			t.Errorf("reviewer = %s/%s", str(d.ReviewerHandle), str(d.ReviewerAccountKind))
		}
		b["reviewer_account_kind"] = "human"
		d, _ = Noergler(encode(t, b))
		if str(d.ReviewerAccountKind) != "human" {
			t.Errorf("kind = %s", str(d.ReviewerAccountKind))
		}
	})
	t.Run("empty reviewer handle is absent", func(t *testing.T) {
		b := base()
		b["reviewer_handle"] = ""
		b["reviewer_account_kind"] = "service"
		d, _ := Noergler(encode(t, b))
		if d.ReviewerHandle != nil || d.ReviewerAccountKind != nil {
			t.Errorf("reviewer = %+v", d)
		}
	})
	t.Run("cost optional, numbers and strings, rounding and range", func(t *testing.T) {
		b := base()
		delete(b, "total_cost_usd")
		if d, err := Noergler(encode(t, b)); err != nil || d.CostUSD != nil {
			t.Fatalf("no cost: %v %v", d, err)
		}
		for in, want := range map[any]string{
			0.25: "0.250000", "1e-3": "0.001000", 0.30000000000000004: "0.300000", "999999.9999994": "999999.999999",
		} {
			b["total_cost_usd"] = in
			d, err := Noergler(encode(t, b))
			if err != nil || str(d.CostUSD) != want {
				t.Errorf("cost %v = %s, %v", in, str(d.CostUSD), err)
			}
		}
	})
	t.Run("integral floats and numeric strings are integers", func(t *testing.T) {
		b := base()
		b["lines_added"] = 5.0
		b["total_runs"] = "2"
		d, err := Noergler(encode(t, b))
		if err != nil || *d.LinesAdded != 5 || *d.TotalRuns != 2 {
			t.Fatalf("draft = %+v, %v", d, err)
		}
	})
	for _, c := range []struct {
		name, loc, typ string
		mutate         func(map[string]any)
	}{
		{"negative tokens", "body.total_prompt_tokens", "greater_than_equal", func(b map[string]any) { b["total_prompt_tokens"] = -1 }},
		{"zero runs", "body.total_runs", "greater_than_equal", func(b map[string]any) { b["total_runs"] = 0 }},
		{"fractional count", "body.lines_added", "int_parsing", func(b map[string]any) { b["lines_added"] = 1.5 }},
		{"beyond int64", "body.total_elapsed_ms", "int_parsing", func(b map[string]any) { b["total_elapsed_ms"] = "99999999999999999999" }},
		{"bool count", "body.files_changed", "int_type", func(b map[string]any) { b["files_changed"] = true }},
		{"missing count", "body.total_findings_count", "missing", func(b map[string]any) { delete(b, "total_findings_count") }},
		{"empty models", "body.models_used", "too_short", func(b map[string]any) { b["models_used"] = []any{} }},
		{"blank model", "body.models_used", "value_error", func(b map[string]any) { b["models_used"] = []any{"m", " "} }},
		{"merged without merge sha", "body.merge_commit_sha", "value_error", func(b map[string]any) { delete(b, "merge_commit_sha") }},
		{"merged with empty merge sha", "body.merge_commit_sha", "value_error", func(b map[string]any) { b["merge_commit_sha"] = "" }},
		{"short merge sha", "body.merge_commit_sha", "string_too_short", func(b map[string]any) { b["merge_commit_sha"] = "abc" }},
		{"negative cost", "body.total_cost_usd", "greater_than_equal", func(b map[string]any) { b["total_cost_usd"] = "-1.0" }},
		{"cost too large", "body.total_cost_usd", "less_than_equal", func(b map[string]any) { b["total_cost_usd"] = 1000000 }},
		{"cost not a number", "body.total_cost_usd", "decimal_parsing", func(b map[string]any) { b["total_cost_usd"] = "cheap" }},
		{"count as a fraction", "body.total_runs", "int_parsing", func(b map[string]any) { b["total_runs"] = "4/2" }},
		{"count in hex", "body.total_runs", "int_parsing", func(b map[string]any) { b["total_runs"] = "0x10" }},
		{"cost as a fraction", "body.total_cost_usd", "decimal_parsing", func(b map[string]any) { b["total_cost_usd"] = "1/2" }},
		{"cost wrong type", "body.total_cost_usd", "decimal_type", func(b map[string]any) { b["total_cost_usd"] = []any{} }},
		{"bad outcome", "body.outcome", "literal_error", func(b map[string]any) { b["outcome"] = "abandoned" }},
		{"bad kind", "body.reviewer_account_kind", "literal_error", func(b map[string]any) { b["reviewer_handle"] = "svc"; b["reviewer_account_kind"] = "robot" }},
		{"unknown field", "body.surprise", "extra_forbidden", func(b map[string]any) { b["surprise"] = 1 }},
		{"missing first review", "body.first_review_at", "missing", func(b map[string]any) { delete(b, "first_review_at") }},
	} {
		t.Run(c.name, func(t *testing.T) {
			b := base()
			c.mutate(b)
			_, err := Noergler(encode(t, b))
			expectInvalid(t, err, c.loc, c.typ)
		})
	}
	t.Run("declined with merge sha", func(t *testing.T) {
		b := fixture(t, "noergler_pr_completed_declined.json")
		b["merge_commit_sha"] = "def4567890abc1234567890abc1234567890abcd"
		_, err := Noergler(encode(t, b))
		expectInvalid(t, err, "body.merge_commit_sha", "value_error")
	})
}

func TestNoerglerFeedback(t *testing.T) {
	base := func() map[string]any { return fixture(t, "noergler_feedback.json") }
	d, err := Noergler(encode(t, base()))
	if err != nil {
		t.Fatal(err)
	}
	if d.DeliveryID != "feedback#finding-2026-04-29-0001#disagreed" || str(d.Actor) != "alice@example.com" ||
		d.PRKey != "proj/payments-api#42" || str(d.Verdict) != "disagreed" || d.Outcome != nil || d.ModelsUsed != nil {
		t.Errorf("draft = %+v", d)
	}
	b := base()
	delete(b, "commit_sha")
	b["repo"] = ""
	if d, err = Noergler(encode(t, b)); err != nil || d.CommitSHA != nil || d.Repo != nil {
		t.Errorf("optional fields: %+v, %v", d, err)
	}
	b = base()
	b["verdict"] = "shrug"
	_, err = Noergler(encode(t, b))
	expectInvalid(t, err, "body.verdict", "literal_error")
	b = base()
	b["total_runs"] = 1
	_, err = Noergler(encode(t, b))
	expectInvalid(t, err, "body.total_runs", "extra_forbidden")
}

func TestNoerglerEventType(t *testing.T) {
	for _, c := range []struct{ body, typ string }{
		{`{"event_type": "surprise"}`, "union_tag_invalid"},
		{`{"event_type": "completed"}`, "union_tag_invalid"},
		{`{"event_type": ""}`, "union_tag_invalid"},
		{`{}`, "union_tag_not_found"},
		{`{"event_type": 1}`, "string_type"},
	} {
		_, err := Noergler([]byte(c.body))
		expectInvalid(t, err, "body.event_type", c.typ)
	}
	_, err := Noergler([]byte(`[]`))
	expectInvalid(t, err, "body", "model_attributes_type")
}

// Every SHA is a join key: a sender's stray whitespace would never match
// Bitbucket's, and the length counts only once trimmed.
func TestSHAsTrimmed(t *testing.T) {
	argo := func(v string) (*string, error) {
		b := fixture(t, "argocd_synced.json")
		b["revision"] = v
		d, err := ArgoCD(encode(t, b), fixedNow)
		if err != nil {
			return nil, err
		}
		if !strings.Contains(d.DeliveryID, "#"+d.Revision+"#") {
			t.Errorf("delivery id %q lacks revision %q", d.DeliveryID, d.Revision)
		}
		return &d.Revision, nil
	}
	noergler := func(file, field string, get func(*NoerglerDraft) *string) func(string) (*string, error) {
		return func(v string) (*string, error) {
			b := fixture(t, file)
			b[field] = v
			d, err := Noergler(encode(t, b))
			if err != nil {
				return nil, err
			}
			return get(d), nil
		}
	}
	for _, c := range []struct {
		loc   string
		parse func(string) (*string, error)
	}{
		{"body.revision", argo},
		{"body.source_commit_sha", noergler("noergler_pr_completed_merged.json", "source_commit_sha", func(d *NoerglerDraft) *string { return d.CommitSHA })},
		{"body.merge_commit_sha", noergler("noergler_pr_completed_merged.json", "merge_commit_sha", func(d *NoerglerDraft) *string { return d.MergeCommitSHA })},
		{"body.commit_sha", noergler("noergler_feedback.json", "commit_sha", func(d *NoerglerDraft) *string { return d.CommitSHA })},
	} {
		t.Run(c.loc, func(t *testing.T) {
			got, err := c.parse("  ABC1234\n")
			if err != nil || str(got) != "abc1234" {
				t.Errorf("sha = %q, %v", str(got), err)
			}
			// Long enough only with the whitespace: too short.
			_, err = c.parse("  abc12 ")
			expectInvalid(t, err, c.loc, "string_too_short")
		})
	}
}

func TestValidationErrorMessage(t *testing.T) {
	_, err := ArgoCD([]byte(`{}`), fixedNow)
	if !strings.Contains(err.Error(), "body.app_name: Field required") {
		t.Errorf("message = %q", err.Error())
	}
}

// A zero time.Time as started_at would overflow duration_seconds at insert.
func TestSpanMustFitDurationColumn(t *testing.T) {
	p := fixture(t, "pipeline_jenkins_completed.json")
	p["started_at"] = "0001-01-01T00:00:00Z"
	_, err := Pipeline(encode(t, p), "checkout")
	expectInvalid(t, err, "body.finished_at", "value_error")
	a := fixture(t, "argocd_synced.json")
	a["finished_at"] = "2100-01-01T00:00:00Z"
	a["started_at"] = "1990-01-01T00:00:00Z"
	_, err = ArgoCD(encode(t, a), fixedNow)
	expectInvalid(t, err, "body.finished_at", "value_error")
	a["started_at"] = "2090-01-01T00:00:00Z"
	if _, err = ArgoCD(encode(t, a), fixedNow); err != nil {
		t.Errorf("a ten-year span rejected: %v", err)
	}
}
