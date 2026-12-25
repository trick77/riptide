package config

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const validConfig = `{
  "teams": [
    {"name": "checkout", "group_email": "team-checkout@example.com"},
    {"name": "platform", "group_email": "Platform <team-platform@example.com>"}
  ],
  "automation": {
    "renovate": {"authors": ["renovate-bot", "renovate[bot]"], "branch_prefixes": ["Renovate/"]},
    "dependabot": {"authors": ["dependabot[bot]"], "branch_prefixes": ["dependabot/"]},
    "noergler": {"authors": ["noergler"], "branch_prefixes": []}
  }
}`

func mustParse(t *testing.T, s string) *Config {
	t.Helper()
	c, err := Parse([]byte(s))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestParseValid(t *testing.T) {
	c := mustParse(t, validConfig)
	if !reflect.DeepEqual(c.TeamNames(), []string{"checkout", "platform"}) {
		t.Errorf("teams = %v", c.TeamNames())
	}
	if c.Teams["checkout"].GroupEmail != "team-checkout@example.com" {
		t.Errorf("email = %q", c.Teams["checkout"].GroupEmail)
	}
	var names []string
	for _, a := range c.Automation {
		names = append(names, a.Name)
	}
	if !reflect.DeepEqual(names, []string{"renovate", "dependabot", "noergler"}) {
		t.Errorf("automation order = %v", names)
	}
	if c.Automation[0].BranchPrefixes[0] != "renovate/" {
		t.Errorf("prefix not lowercased: %v", c.Automation[0].BranchPrefixes)
	}
	if c.Environments.ProductionStage != DefaultProductionStage || len(c.Environments.IgnoredStages) != 0 {
		t.Errorf("environments = %+v", c.Environments)
	}
}

func TestParseEmptyAndNullSections(t *testing.T) {
	c := mustParse(t, `{"teams": null, "automation": null, "environments": null, "unrelated": 1}`)
	if len(c.Teams) != 0 || len(c.Automation) != 0 || c.Environments.ProductionStage != "prod" {
		t.Errorf("config = %+v", c)
	}
}

func TestParseRejects(t *testing.T) {
	for _, c := range []struct{ name, body, want string }{
		{"non-object root", `[]`, "JSON object"},
		{"null root", `null`, "JSON object"},
		{"invalid json", `{`, "invalid JSON"},
		{"teams not a list", `{"teams": {}}`, "`teams` must be a list"},
		{"team not an object", `{"teams": ["x"]}`, "teams[0] must be an object"},
		{"invalid email", `{"teams": [{"name": "x", "group_email": "not-an-email"}]}`, "group_email"},
		{"email without dot in domain", `{"teams": [{"name": "x", "group_email": "a@localhost"}]}`, "group_email"},
		{"missing email", `{"teams": [{"name": "x"}]}`, "group_email"},
		{"duplicate team", `{"teams": [{"name": "x", "group_email": "a@b.c"}, {"name": "x", "group_email": "a@b.c"}]}`, "duplicate team"},
		{"missing name", `{"teams": [{"group_email": "a@b.c"}]}`, "missing `name`"},
		{"numeric name", `{"teams": [{"name": 3, "group_email": "a@b.c"}]}`, "missing `name`"},
		{"automation not an object", `{"automation": []}`, "`automation` must be an object"},
		{"automation source not an object", `{"automation": {"x": []}}`, "automation.x must be an object"},
		{"authors a string", `{"automation": {"x": {"authors": "bot"}}}`, "automation.x.authors must be a list of strings"},
		{"authors with a number", `{"automation": {"x": {"authors": [1]}}}`, "must be a list of strings"},
		{"empty prefix", `{"automation": {"x": {"branch_prefixes": [""]}}}`, "non-empty strings"},
		{"duplicate source", `{"automation": {"x": {}, "x": {}}}`, "duplicate automation source"},
		{"environments not an object", `{"environments": []}`, "`environments` must be an object"},
		{"empty production stage", `{"environments": {"production_stage": " "}}`, "production_stage"},
		{"ignored stages not a list", `{"environments": {"ignored_stages": "dev"}}`, "ignored_stages"},
		{"ignored stages null", `{"environments": {"ignored_stages": null}}`, "ignored_stages"},
		{"empty ignored stage", `{"environments": {"ignored_stages": [""]}}`, "ignored_stages"},
		{"prod in ignored", `{"environments": {"production_stage": "Prod", "ignored_stages": ["PROD"]}}`, "production_stage"},
		{"excluded projects a string", `{"excluded_projects": "DD"}`, "`excluded_projects` must be a list of strings"},
		{"excluded project a number", `{"excluded_projects": [1]}`, "`excluded_projects` must be a list of strings"},
		{"empty excluded project", `{"excluded_projects": [""]}`, "`excluded_projects` entries must be non-empty strings"},
		{"blank excluded project", `{"excluded_projects": [" "]}`, "`excluded_projects` entries must be non-empty strings"},
		{"jira not an object", `{"jira": "https://jira.example.com"}`, "`jira` must be an object"},
		{"jira base url a number", `{"jira": {"base_url": 1}}`, "`jira.base_url` must be a string"},
		{"jira base url relative", `{"jira": {"base_url": "jira.example.com"}}`, "`jira.base_url` must be an absolute"},
		{"jira base url empty", `{"jira": {"base_url": ""}}`, "`jira.base_url` must be an absolute"},
		{"jira base url ftp", `{"jira": {"base_url": "ftp://jira.example.com"}}`, "`jira.base_url` must be an absolute"},
		{"jira base url query", `{"jira": {"base_url": "https://jira.example.com/?a=1"}}`, "`jira.base_url` must be an absolute"},
		{"jira base url bare query", `{"jira": {"base_url": "https://jira.example.com?"}}`, "`jira.base_url` must be an absolute"},
		{"jira base url bare fragment", `{"jira": {"base_url": "https://jira.example.com/#/"}}`, "`jira.base_url` must be an absolute"},
		{"jira base url credentials", `{"jira": {"base_url": "https://svc:token@jira.example.com"}}`, "`jira.base_url` must be an absolute"},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, err := Parse([]byte(c.body))
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("err = %v, want %q", err, c.want)
			}
		})
	}
}

func TestEnvironments(t *testing.T) {
	c := mustParse(t, `{"environments": {"production_stage": " PROD ", "ignored_stages": ["DEV", " entw", "syst"]}}`)
	if c.Environments.ProductionStage != "prod" {
		t.Errorf("stage = %q", c.Environments.ProductionStage)
	}
	if !reflect.DeepEqual(c.Environments.IgnoredStages, map[string]bool{"dev": true, "entw": true, "syst": true}) {
		t.Errorf("ignored = %v", c.Environments.IgnoredStages)
	}
}

func TestJiraBaseURL(t *testing.T) {
	for body, want := range map[string]string{
		`{}`:                           "",
		`{"jira": null}`:               "",
		`{"jira": {}}`:                 "",
		`{"jira": {"base_url": null}}`: "",
		`{"jira": {"base_url": " https://jira.example.com/ "}}`: "https://jira.example.com",
		`{"jira": {"base_url": "https://example.com/jira"}}`:    "https://example.com/jira",
		`{"jira": {"base_url": "https://example.com/a b"}}`:     "https://example.com/a%20b",
	} {
		if got := mustParse(t, body).JiraBaseURL; got != want {
			t.Errorf("%s: %q, want %q", body, got, want)
		}
	}
}

func TestExcludedProjects(t *testing.T) {
	c := mustParse(t, `{"excluded_projects": ["DD", " tools "]}`)
	for key, want := range map[string]bool{"DD": true, "dd": true, "TOOLS": true, "SHOP": false, "": false} {
		if got := c.ExcludedProject(key); got != want {
			t.Errorf("ExcludedProject(%q) = %v, want %v", key, got, want)
		}
	}
	for _, body := range []string{`{}`, `{"excluded_projects": null}`, `{"excluded_projects": []}`} {
		if c := mustParse(t, body); c.ExcludedProject("DD") {
			t.Errorf("%s excludes DD", body)
		}
	}
}

func TestDetectAutomationSource(t *testing.T) {
	c := mustParse(t, validConfig)
	c.Automation = append(c.Automation, AutomationSource{Name: "code-scan"})
	for _, tc := range []struct {
		name                    string
		author, display, branch string
		service                 bool
		want                    string
	}{
		{"author match", "renovate-bot", "", "", false, "renovate"},
		{"author match is case-insensitive", "Renovate-Bot", "", "", false, "renovate"},
		{"branch prefix", "alice", "", "renovate/something", false, "renovate"},
		{"configured prefix lowercased", "alice", "", "renovate/x", false, "renovate"},
		{"bot-shaped fallback", "some-bot", "", "feature/x", false, "other-bot"},
		{"bracket bot", "thing[bot]", "", "", false, "other-bot"},
		{"bot- prefix", "bot-deploy", "", "", false, "other-bot"},
		{"human", "alice", "", "feature/x", false, ""},
		{"review bot by login", "noergler", "", "", false, "noergler"},
		{"host service account", "bitbucket.system-user", "", "", true, "service-account"},
		{"configured source beats service flag", "renovate-bot", "", "", true, "renovate"},
		{"service flag beats bot shape", "ci-bot", "", "", true, "service-account"},
		{"human stays human", "alice", "Alice", "feature/x", false, ""},
		{"display name match", "rop", "noergler", "", false, "noergler"},
		{"display name case-insensitive", "rop", "Noergler", "", false, "noergler"},
		{"bot-shaped display name", "svc01", "release-bot", "", false, "other-bot"},
		{"human display name", "alice", "Alice Example", "feature/x", false, ""},
		{"nothing at all", "", "", "", false, ""},
		// The name rule is read's only: ingest writes what it wrote before.
		{"source named in the login, at ingest", "renovate_kasse", "", "", false, ""},
		{"two-word source, at ingest", "x", "Code Scan Kasse", "", false, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := c.DetectAutomationSource(tc.author, tc.display, tc.branch, tc.service); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

// On read, a source's name as a whole word of a login or display name is
// automation too; the ingest rules still are.
func TestAutomatedAtRead(t *testing.T) {
	c := mustParse(t, validConfig)
	c.Automation = append(c.Automation, AutomationSource{Name: "code-scan"})
	for _, tc := range []struct {
		name, author, display string
		want                  bool
	}{
		{"configured author", "renovate-bot", "", true},
		{"bot shape", "some-bot", "", true},
		{"human", "alice", "Alice Example", false},
		// A source of two words matches them in a row only.
		{"two-word source", "x", "Code Scan Kasse", true},
		{"two-word source apart", "x", "Scan Code", false},
		// A dependency bot run as an ordinary user, named after its tool and
		// team: caught on a push to the trunk too, where no branch prefix is.
		{"source named in the login", "renovate_kasse", "", true},
		{"source named in the display name", "u4712", "Dependabot Kasse", true},
		{"source name between other words", "svc.renovate.kasse2", "", true},
		// The letters inside a longer word are no name.
		{"letters in a longer word", "renovates", "Inga Renovatebaum", false},
		{"letters in a person's name", "anoerglern", "Anna Dependabotsky", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := c.AutomatedAtRead(tc.author, tc.display); got != tc.want {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}

// A source name of fewer than four letters would catch every person with
// that word in a name: named at load, kept.
func TestShortSourceNames(t *testing.T) {
	c := mustParse(t, `{"automation": {"renovate": {"authors": ["renovate-bot"]}, "ci": {}, "x-1": {}, "snyk": {}}}`)
	if got := c.ShortSourceNames(); !reflect.DeepEqual(got, []string{"ci", "x-1"}) {
		t.Errorf("short = %v", got)
	}
}

// --- keys --------------------------------------------------------------------

func TestParseKeys(t *testing.T) {
	k, err := ParseKeys([]byte(`{"checkout": {"bitbucket": "b", "argocd": "a"}, "platform": {"jenkins": "j"}}`))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(k.TeamNames(), []string{"checkout", "platform"}) {
		t.Errorf("teams = %v", k.TeamNames())
	}
	if s, ok := k.Secret("checkout", "bitbucket"); !ok || s != "b" {
		t.Errorf("secret = %q %v", s, ok)
	}
	if _, ok := k.Secret("checkout", "jenkins"); ok {
		t.Error("absent source has a secret")
	}
	if _, ok := k.Secret("ghost", "bitbucket"); ok {
		t.Error("unknown team has a secret")
	}
	if !k.Has("platform") || k.Has("ghost") {
		t.Error("Has is wrong")
	}
}

func TestParseKeysRejects(t *testing.T) {
	for _, c := range []struct{ name, body, want string }{
		{"non-object root", `[]`, "JSON object"},
		{"null root", `null`, "JSON object"},
		{"invalid json", `{`, "invalid JSON"},
		{"flat string value", `{"checkout": "raw"}`, "object of source"},
		{"empty inner object", `{"checkout": {}}`, "non-empty object"},
		{"unknown source", `{"checkout": {"github": "x"}}`, "unknown source"},
		{"empty token", `{"checkout": {"argocd": ""}}`, "non-empty string"},
		{"non-string token", `{"checkout": {"argocd": 1}}`, "non-empty string"},
		{"empty team", `{"": {"argocd": "a"}}`, "non-empty string"},
		{"token shared by two teams", `{"a": {"argocd": "same"}, "b": {"jenkins": "same"}}`, "share a token"},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, err := ParseKeys([]byte(c.body))
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("err = %v, want %q", err, c.want)
			}
		})
	}
	// One team reusing a token across its own sources is its own business.
	if _, err := ParseKeys([]byte(`{"a": {"argocd": "same", "jenkins": "same"}}`)); err != nil {
		t.Errorf("same-team reuse rejected: %v", err)
	}
}

func TestLookup(t *testing.T) {
	k, _ := ParseKeys([]byte(`{"checkout": {"argocd": "a-raw", "jenkins": "j"}, "platform": {"argocd": "p-raw", "bitbucket": "bb"}}`))
	for _, c := range []struct {
		token, source, want string
	}{
		{"a-raw", SourceArgoCD, "checkout"},
		{"p-raw", SourceArgoCD, "platform"},
		{"a-raw", SourceBitbucket, ""},
		{"a-raw", "github", ""},
		{"wrong", SourceArgoCD, ""},
		{"", SourceArgoCD, ""},
		{"a-rawé", SourceArgoCD, ""},
	} {
		got, ok := k.Lookup(c.token, c.source)
		if got != c.want || ok != (c.want != "") {
			t.Errorf("Lookup(%q, %q) = %q %v, want %q", c.token, c.source, got, ok, c.want)
		}
	}
	for token, want := range map[string]string{"a-raw": "checkout", "j": "checkout", "bb": "platform", "nope": "", "": ""} {
		if got, _ := k.LookupAnySource(token); got != want {
			t.Errorf("LookupAnySource(%q) = %q, want %q", token, got, want)
		}
	}
}

func TestCrossValidate(t *testing.T) {
	cfg := mustParse(t, validConfig)
	keys, _ := ParseKeys([]byte(`{"checkout": {"argocd": "a"}}`))
	if _, err := CrossValidate(cfg, keys); err == nil || !strings.Contains(err.Error(), "platform") {
		t.Fatalf("missing keys not reported: %v", err)
	}
	keys, _ = ParseKeys([]byte(`{"checkout": {"argocd": "a"}, "platform": {"argocd": "p"}, "extra": {"argocd": "e"}}`))
	extra, err := CrossValidate(cfg, keys)
	if err != nil || !reflect.DeepEqual(extra, []string{"extra"}) {
		t.Fatalf("extra = %v, %v", extra, err)
	}
}

// --- runtime -----------------------------------------------------------------

type logCapture struct{ bytes.Buffer }

func (l *logCapture) messages() []string {
	var out []string
	for _, line := range strings.Split(strings.TrimSpace(l.String()), "\n") {
		if line == "" {
			continue
		}
		var m map[string]any
		_ = json.Unmarshal([]byte(line), &m)
		out = append(out, m["msg"].(string))
	}
	return out
}

// count is how many lines carry one of msgs: one per structured line, so a
// message name inside another field never counts twice.
func (l *logCapture) count(msgs ...string) int {
	n := 0
	for _, m := range l.messages() {
		for _, want := range msgs {
			if m == want {
				n++
			}
		}
	}
	return n
}

// cfgFailures and keysFailures are the rejected versions reported so far.
func (l *logCapture) cfgFailures() int { return l.count("config_stat_failed", "config_reload_failed") }
func (l *logCapture) keysFailures() int {
	return l.count("team_keys_stat_failed", "team_keys_reload_failed")
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

const twoTeamKeys = `{"checkout": {"argocd": "a"}, "platform": {"argocd": "p"}}`

func newRuntime(t *testing.T) (*Runtime, string, string, *logCapture) {
	t.Helper()
	dir := t.TempDir()
	cfgPath, keysPath := filepath.Join(dir, "riptide.json"), filepath.Join(dir, "team-keys.json")
	write(t, cfgPath, validConfig)
	write(t, keysPath, twoTeamKeys)
	logs := &logCapture{}
	rt, err := Load(cfgPath, keysPath, slog.New(slog.NewJSONHandler(logs, nil)))
	if err != nil {
		t.Fatal(err)
	}
	return rt, cfgPath, keysPath, logs
}

func TestLoadFailures(t *testing.T) {
	dir := t.TempDir()
	cfgPath, keysPath := filepath.Join(dir, "c.json"), filepath.Join(dir, "k.json")
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	if _, err := Load(cfgPath, keysPath, log); err == nil {
		t.Error("missing config accepted")
	}
	write(t, cfgPath, `[]`)
	if _, err := Load(cfgPath, keysPath, log); err == nil {
		t.Error("bad config accepted")
	}
	write(t, cfgPath, validConfig)
	if _, err := Load(cfgPath, keysPath, log); err == nil {
		t.Error("missing keys accepted")
	}
	write(t, keysPath, `{"checkout": "x"}`)
	if _, err := Load(cfgPath, keysPath, log); err == nil {
		t.Error("bad keys accepted")
	}
	write(t, keysPath, `{"checkout": {"argocd": "a"}}`)
	if _, err := Load(cfgPath, keysPath, log); err == nil || !strings.Contains(err.Error(), "platform") {
		t.Errorf("team without keys accepted: %v", err)
	}
	logs := &logCapture{}
	write(t, keysPath, `{"checkout": {"argocd": "a"}, "platform": {"argocd": "p"}, "ghost": {"argocd": "g"}}`)
	if _, err := Load(cfgPath, keysPath, slog.New(slog.NewJSONHandler(logs, nil))); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(logs.String(), "team_keys_extra_entries") || !strings.Contains(logs.String(), "ghost") {
		t.Errorf("extra keys not warned: %s", logs.String())
	}
}

// A source name too short to tell a bot by is warned of, at load and on a
// reload alike; the config stays live.
func TestShortSourceNameWarned(t *testing.T) {
	rt, cfgPath, _, logs := newRuntime(t)
	if strings.Contains(logs.String(), "automation_source_name_short") {
		t.Fatalf("valid config warned: %s", logs.String())
	}
	short := strings.Replace(validConfig, `"automation": {`, `"automation": {"ci": {"authors": ["ci-1"]},`, 1)
	write(t, cfgPath, short)
	rt.Reload()
	if !strings.Contains(logs.String(), "automation_source_name_short") || len(rt.Config().Automation) != 4 {
		t.Errorf("reload: %s", logs.String())
	}
	logs = &logCapture{}
	if _, err := Load(cfgPath, filepath.Join(filepath.Dir(cfgPath), "team-keys.json"),
		slog.New(slog.NewJSONHandler(logs, nil))); err != nil || !strings.Contains(logs.String(), `"ci"`) {
		t.Errorf("load: %v %s", err, logs.String())
	}
}

func TestReloadPicksUpChanges(t *testing.T) {
	rt, cfgPath, keysPath, logs := newRuntime(t)
	rt.Reload()
	if len(logs.messages()) != 0 {
		t.Fatalf("unchanged reload logged: %v", logs.messages())
	}
	write(t, keysPath, `{"checkout": {"argocd": "a"}, "platform": {"argocd": "p"}, "team-y": {"argocd": "y"}}`)
	write(t, cfgPath, strings.Replace(validConfig, `"teams": [`, `"teams": [{"name": "team-y", "group_email": "y@example.com"},`, 1))
	rt.Reload()
	if _, ok := rt.Config().Teams["team-y"]; !ok {
		t.Error("config change not picked up")
	}
	if team, _ := rt.Keys().Lookup("y", SourceArgoCD); team != "team-y" {
		t.Error("key change not picked up")
	}
	got := strings.Join(logs.messages(), ",")
	if got != "config_reloaded,team_keys_reloaded" {
		t.Errorf("logs = %s", got)
	}
}

func TestReloadKeepsOldOnFailure(t *testing.T) {
	rt, cfgPath, keysPath, logs := newRuntime(t)
	write(t, cfgPath, `{"teams": [{"name": "x"}]}`)
	write(t, keysPath, `not json`)
	rt.Reload()
	if logs.cfgFailures() != 1 || logs.keysFailures() != 1 {
		t.Errorf("failures = %d/%d", logs.cfgFailures(), logs.keysFailures())
	}
	if _, ok := rt.Config().Teams["checkout"]; !ok {
		t.Error("old config dropped")
	}
	if team, _ := rt.Keys().Lookup("a", SourceArgoCD); team != "checkout" {
		t.Error("old keys dropped")
	}
	if got := strings.Join(logs.messages(), ","); got != "config_reload_failed,team_keys_reload_failed" {
		t.Errorf("logs = %s", got)
	}
}

func TestReloadRejectsInconsistentPair(t *testing.T) {
	rt, cfgPath, keysPath, logs := newRuntime(t)
	// A config team without keys: rejected, the old config stays.
	write(t, cfgPath, strings.Replace(validConfig, `"teams": [`, `"teams": [{"name": "team-y", "group_email": "y@example.com"},`, 1))
	rt.Reload()
	if _, ok := rt.Config().Teams["team-y"]; ok || logs.cfgFailures() != 1 {
		t.Fatal("inconsistent config applied")
	}
	// Removing a configured team's keys: rejected too.
	write(t, keysPath, `{"checkout": {"argocd": "a"}}`)
	rt.Reload()
	if !rt.Keys().Has("platform") || logs.keysFailures() != 1 {
		t.Fatal("keys for a configured team were dropped")
	}
	// The keys arrive: both files now agree and both apply.
	write(t, keysPath, `{"checkout": {"argocd": "a"}, "platform": {"argocd": "p"}, "team-y": {"argocd": "y"}}`)
	rt.Reload()
	if _, ok := rt.Config().Teams["team-y"]; !ok || !rt.Keys().Has("team-y") {
		t.Fatal("consistent pair not applied")
	}
	if !strings.Contains(logs.String(), "missing entries for teams in the config") {
		t.Errorf("reason not logged: %s", logs.String())
	}
}

func TestReloadStatFailure(t *testing.T) {
	rt, cfgPath, _, logs := newRuntime(t)
	if err := os.Remove(cfgPath); err != nil {
		t.Fatal(err)
	}
	rt.Reload()
	if logs.cfgFailures() != 1 || logs.count("config_stat_failed") != 1 {
		t.Errorf("failures = %d, logs = %s", logs.cfgFailures(), logs.String())
	}
	if _, ok := rt.Config().Teams["checkout"]; !ok {
		t.Error("config dropped")
	}
}

func TestReloadExtraKeysWarn(t *testing.T) {
	rt, _, keysPath, logs := newRuntime(t)
	write(t, keysPath, `{"checkout": {"argocd": "a"}, "platform": {"argocd": "p"}, "ghost": {"argocd": "g"}}`)
	rt.Reload()
	if !strings.Contains(logs.String(), "team_keys_extra_entries") {
		t.Errorf("logs = %s", logs.String())
	}
}

// A config waiting for keys the kubelet has not mounted yet is the normal
// rollout order: it is reported once, not on every tick, and applies as soon
// as the keys arrive.
func TestReloadReportsEachFailureOnce(t *testing.T) {
	rt, cfgPath, keysPath, logs := newRuntime(t)
	write(t, cfgPath, strings.Replace(validConfig, `"teams": [`, `"teams": [{"name": "team-y", "group_email": "y@example.com"},`, 1))
	for i := 0; i < 3; i++ {
		rt.Reload()
	}
	if logs.cfgFailures() != 1 || logs.count("config_reload_failed") != 1 {
		t.Fatalf("failures = %d, logs = %s", logs.cfgFailures(), logs.String())
	}
	write(t, keysPath, `{"checkout": {"argocd": "a"}, "platform": {"argocd": "p"}, "team-y": {"argocd": "y"}}`)
	rt.Reload()
	if _, ok := rt.Config().Teams["team-y"]; !ok {
		t.Fatal("config not applied once its keys arrived")
	}
	// A broken file, then a different broken file: two reports.
	write(t, keysPath, `nope`)
	rt.Reload()
	rt.Reload()
	write(t, keysPath, `still nope`)
	rt.Reload()
	if logs.keysFailures() != 2 {
		t.Errorf("keys failures = %d", logs.keysFailures())
	}
	// Reverting to the live version clears it, so the same breakage later is
	// reported again.
	write(t, keysPath, `{"checkout": {"argocd": "a"}, "platform": {"argocd": "p"}, "team-y": {"argocd": "y"}}`)
	rt.Reload()
	write(t, keysPath, `still nope`)
	rt.Reload()
	if logs.keysFailures() != 3 {
		t.Errorf("keys failures after revert = %d", logs.keysFailures())
	}
	// A missing file is a stat failure, also reported once.
	if err := os.Remove(cfgPath); err != nil {
		t.Fatal(err)
	}
	rt.Reload()
	rt.Reload()
	if logs.count("config_stat_failed") != 1 {
		t.Errorf("logs = %s", logs.String())
	}
}

// A broken config, reverted while mismatched keys wait: the pair actually
// checked (live config + new keys) did not change, so nothing is reported
// twice.
func TestReloadRevertDoesNotRecount(t *testing.T) {
	rt, cfgPath, keysPath, logs := newRuntime(t)
	write(t, cfgPath, `not json`)
	write(t, keysPath, `{"checkout": {"argocd": "a"}}`) // drops platform: inconsistent
	rt.Reload()
	if logs.cfgFailures() != 1 || logs.keysFailures() != 1 {
		t.Fatalf("failures = %d/%d", logs.cfgFailures(), logs.keysFailures())
	}
	write(t, cfgPath, validConfig)
	rt.Reload()
	rt.Reload()
	if logs.cfgFailures() != 1 || logs.keysFailures() != 1 {
		t.Errorf("reported again: %d/%d", logs.cfgFailures(), logs.keysFailures())
	}
}

// A config waiting for its keys is reported once, even when a keys file that
// still lacks the team arrives in between.
func TestConfigWaitingForKeysReportsOnce(t *testing.T) {
	rt, cfgPath, keysPath, logs := newRuntime(t)
	write(t, cfgPath, strings.Replace(validConfig, `"teams": [`, `"teams": [{"name": "team-y", "group_email": "y@example.com"},`, 1))
	rt.Reload()
	write(t, keysPath, `{"checkout": {"argocd": "a"}, "platform": {"argocd": "p"}, "other": {"argocd": "o"}}`)
	rt.Reload()
	if logs.cfgFailures() != 1 {
		t.Errorf("config failures = %d", logs.cfgFailures())
	}
}

// A file that does not fit the other, taken back and deployed again
// unchanged, is reported again.
func TestReloadReportsAWithdrawnMismatchAgain(t *testing.T) {
	rt, cfgPath, keysPath, logs := newRuntime(t)
	for i := range 2 {
		write(t, cfgPath, strings.Replace(validConfig, `"teams": [`, `"teams": [{"name": "team-y", "group_email": "y@example.com"},`, 1))
		rt.Reload()
		write(t, cfgPath, validConfig)
		rt.Reload()
		write(t, keysPath, `{"checkout": {"argocd": "a"}}`)
		rt.Reload()
		write(t, keysPath, twoTeamKeys)
		rt.Reload()
		if logs.cfgFailures() != i+1 || logs.keysFailures() != i+1 {
			t.Fatalf("round %d: failures = %d/%d", i+1, logs.cfgFailures(), logs.keysFailures())
		}
	}
}

// A config waiting for its team's keys does not hold back a key rotation, nor
// keys that drop a configured team an unrelated config change.
func TestReloadAppliesTheFileThatFitsTheLiveOther(t *testing.T) {
	withTeamY := strings.Replace(validConfig, `"teams": [`, `"teams": [{"name": "team-y", "group_email": "y@example.com"},`, 1)
	t.Run("rotated keys", func(t *testing.T) {
		rt, cfgPath, keysPath, logs := newRuntime(t)
		write(t, cfgPath, withTeamY)
		rt.Reload()
		write(t, keysPath, `{"checkout": {"argocd": "rotated"}, "platform": {"argocd": "p"}}`)
		rt.Reload()
		if team, _ := rt.Keys().Lookup("rotated", SourceArgoCD); team != "checkout" {
			t.Error("rotated key refused")
		}
		if team, _ := rt.Keys().Lookup("a", SourceArgoCD); team != "" {
			t.Error("the old key still works")
		}
		if _, ok := rt.Config().Teams["team-y"]; ok || logs.cfgFailures() != 1 || logs.keysFailures() != 0 {
			t.Errorf("team-y live %v, failures %d/%d; want the config alone rejected, once", ok, logs.cfgFailures(),
				logs.keysFailures())
		}
		write(t, keysPath, `{"checkout": {"argocd": "rotated"}, "platform": {"argocd": "p"}, "team-y": {"argocd": "y"}}`)
		rt.Reload()
		if _, ok := rt.Config().Teams["team-y"]; !ok || !rt.Keys().Has("team-y") {
			t.Error("the waiting config not applied once its keys arrived")
		}
	})
	t.Run("config change", func(t *testing.T) {
		rt, cfgPath, keysPath, logs := newRuntime(t)
		write(t, keysPath, `{"checkout": {"argocd": "a"}}`)
		rt.Reload()
		write(t, cfgPath, strings.Replace(validConfig, `"automation": {`, `"automation": {"cibot": {"authors": ["cibot-1"]},`, 1))
		rt.Reload()
		if len(rt.Config().Automation) != 4 {
			t.Error("config change refused")
		}
		if !rt.Keys().Has("platform") || logs.keysFailures() != 1 || logs.cfgFailures() != 0 {
			t.Errorf("failures %d/%d, want the keys alone rejected, once", logs.cfgFailures(), logs.keysFailures())
		}
	})
}
