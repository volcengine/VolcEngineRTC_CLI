// Copyright (c) 2026 Beijing Volcano Engine Technology Ltd.
// SPDX-License-Identifier: MIT

package skillscan_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/volcengine/VolcEngineRTC_CLI/internal/config"
	"github.com/volcengine/VolcEngineRTC_CLI/internal/errorcodes"
)

// These tests lock in the byted-interactai-guide Skill architecture invariants from
// change refactor-vertc-skill-architecture: one thin-router SKILL.md that routes
// to a FLAT references/ set, clear per-file domain declarations, and a Web SDK
// diagnosis domain that stays independent of Voice Agent concepts (so it can be
// reused by a future pure Web SDK skill without a rewrite). moduleRoot is shared
// with content_test.go in this package.

const interactAIGuideSkillDir = "skills/byted-interactai-guide"

var expectedReferenceDomains = map[string]string{
	"documentation-retrieval.md":       "product-capability",
	"managed-agent.md":                 "voice-agent",
	"web-sdk-diagnosis.md":             "web-sdk",
	"voice-agent-runtime.md":           "voice-agent",
	"voice-agent-config.md":            "voice-agent",
	"voice-agent-config-model.md":      "voice-agent",
	"voice-agent-config-validation.md": "voice-agent",
	"voice-agent-config-output.md":     "voice-agent",
	"voicechat-api.md":                 "voice-agent",
	"integration-flow.md":              "integration",
	"integration-stages.md":            "integration",
	"capabilities.md":                  "product-capability",
	"topic-doc-catalog.md":             "product-capability",
}

var allowedDomains = map[string]bool{
	"web-sdk": true, "voice-agent": true, "integration": true, "auth": true,
	"product-capability": true,
}

func readSkillFile(t *testing.T, rel string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(moduleRoot(t), interactAIGuideSkillDir, rel))
	if err != nil {
		t.Fatalf("read %s: %v", rel, err)
	}
	return strings.ReplaceAll(string(data), "\r\n", "\n")
}

// declaredDomain extracts the "**Domain**: <value>" marker from a reference.
func declaredDomain(body string) (string, bool) {
	for _, line := range strings.Split(body, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "**Domain**:") {
			return strings.TrimSpace(strings.TrimPrefix(line, "**Domain**:")), true
		}
	}
	return "", false
}

// TestVoiceAgentReferencesAreFlat asserts the expected references exist as
// files directly under references/ (no nested subdirectories), matching the flat
// structure the current scanner/enumerator support.
func TestVoiceAgentReferencesAreFlat(t *testing.T) {
	refDir := filepath.Join(moduleRoot(t), interactAIGuideSkillDir, "references")
	entries, err := os.ReadDir(refDir)
	if err != nil {
		t.Fatalf("read references dir: %v", err)
	}
	found := map[string]bool{}
	for _, e := range entries {
		if e.IsDir() {
			t.Errorf("references/ must stay flat, found subdirectory %q", e.Name())
			continue
		}
		found[e.Name()] = true
	}
	for name := range expectedReferenceDomains {
		if !found[name] {
			t.Errorf("missing expected reference %q", name)
		}
	}
}

// TestVoiceAgentReferenceDomainsDeclared asserts every reference declares a domain
// from the allowed domain set, with the expected mapping.
func TestVoiceAgentReferenceDomainsDeclared(t *testing.T) {
	for name, want := range expectedReferenceDomains {
		body := readSkillFile(t, filepath.Join("references", name))
		got, ok := declaredDomain(body)
		if !ok {
			t.Errorf("%s: missing '**Domain**:' declaration", name)
			continue
		}
		if !allowedDomains[got] {
			t.Errorf("%s: domain %q not in the allowed set", name, got)
		}
		if got != want {
			t.Errorf("%s: domain = %q, want %q", name, got, want)
		}
	}
}

// TestWebSdkDiagnosisHasNoVoiceAgentConcepts asserts the Web SDK domain stays
// reusable by a pure Web SDK scenario — it must not depend on Voice Agent
// concepts (spec agent-scene-skills: "Web SDK 诊断域可复用").
func TestWebSdkDiagnosisHasNoVoiceAgentConcepts(t *testing.T) {
	body := readSkillFile(t, filepath.Join("references", "web-sdk-diagnosis.md"))
	// Substring bans: "VoiceChat" already covers Start/Update/StopVoiceChat.
	for _, tok := range []string{"VoiceChat", "Task ID", "TaskId"} {
		if strings.Contains(body, tok) {
			t.Errorf("web-sdk-diagnosis.md must not reference Voice Agent concept %q", tok)
		}
	}
	// Acronyms are matched on word boundaries so an ordinary English word or URL
	// path that happens to contain the substring (e.g. "vad") is not a false hit.
	acronyms := regexp.MustCompile(`\b(ASR|VAD|LLM|TTS)\b`)
	if m := acronyms.FindString(body); m != "" {
		t.Errorf("web-sdk-diagnosis.md must not reference Voice Agent concept %q", m)
	}
}

// TestSkillRoutesToAllReferences asserts the thin-router SKILL.md links to every
// reference (route table), so no domain is orphaned.
func TestSkillRoutesToAllReferences(t *testing.T) {
	skill := readSkillFile(t, "SKILL.md") + "\n" +
		readSkillFile(t, filepath.Join("references", "voice-agent-config.md"))
	for name := range expectedReferenceDomains {
		link := "references/" + name
		if !strings.Contains(skill, link) {
			t.Errorf("SKILL.md does not route to %q", link)
		}
	}
}

func requireIdentifiers(t *testing.T, body string, identifiers ...string) {
	t.Helper()
	for _, id := range identifiers {
		if !strings.Contains(body, id) {
			t.Errorf("missing contract identifier %q", id)
		}
	}
}

func TestManagedAgentCommands(t *testing.T) {
	router := readSkillFile(t, "SKILL.md")
	if strings.Contains(router, "arkcli ") {
		t.Error("ArkCLI commands belong in the optional task reference")
	}
	ref := readSkillFile(t, "references/managed-agent.md")
	requireIdentifiers(t, ref, "arkcli auth status", "--networking-type limited",
		"DispatchToMA", "arkcli agent session events list", "user.message", "maev",
		"end_turn", "arkcli agent session artifacts list")
	for _, resource := range []string{"agent", "env"} {
		prefix := "arkcli agent " + resource
		requireIdentifiers(t, ref, prefix+" list", prefix+" get", prefix+" create")
		for _, line := range strings.Split(ref, "\n") {
			if strings.Contains(line, prefix+" create ") && !strings.Contains(line, "--dry-run") {
				t.Errorf("%s creation command needs a preview", resource)
			}
		}
	}
	if regexp.MustCompile(`agent-\d{14}-[A-Za-z0-9]+`).MatchString(router + ref) {
		t.Fatal("use agent IDs from the selected project")
	}
}

func referenceJSON(t *testing.T, name string) map[string]any {
	t.Helper()
	ref := readSkillFile(t, filepath.Join("references", name))
	_, rest, open := strings.Cut(ref, "```json\n")
	raw, _, closeFence := strings.Cut(rest, "\n```")
	if !open || !closeFence {
		t.Fatalf("%s: missing JSON example", name)
	}
	var value map[string]any
	if err := json.Unmarshal([]byte(raw), &value); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return value
}

func TestManagedAgentExampleMatchesSceneContract(t *testing.T) {
	core := referenceJSON(t, "voice-agent-config-model.md")
	managed := referenceJSON(t, "managed-agent.md")
	params, ok := managed["ProviderParams"].(map[string]any)
	if _, present := params["ApiKey"]; !ok || present || managed["Enable"] != false {
		t.Fatal("scene example must start disabled without credentials")
	}
	for field, value := range map[string]any{
		"AgentId": params["AgentId"], "EnvironmentId": params["EnvironmentId"],
		"FunctionDescription": managed["FunctionDescription"], "ComfortWords": managed["ComfortWords"],
	} {
		v, _ := value.(string)
		if !strings.HasPrefix(v, "<") || !strings.HasSuffix(v, ">") || len(v) <= 2 {
			t.Errorf("expected placeholder for %s", field)
		}
	}
	cfg, ok := core["Config"].(map[string]any)
	if !ok {
		t.Fatal("missing Config object")
	}
	ref := readSkillFile(t, "references/managed-agent.md")
	requireIdentifiers(t, ref, "ProviderParams.ApiKey")
	env := regexp.MustCompile(`\$\{[A-Z_][A-Z0-9_]*\}`).FindString(ref)
	if env == "" {
		t.Fatal("missing credential environment reference")
	}
	params["ApiKey"] = env
	managed["Enable"] = true
	cfg["ManagedAgentConfig"] = managed
	raw, err := json.Marshal(map[string]any{"SceneConfig": map[string]any{}, "VoiceChat": core})
	if err != nil {
		t.Fatal(err)
	}
	scene, err := config.ParseServerSceneJSON(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(scene.ManagedAgentEnv) != 1 || scene.ManagedAgentEnv[0] != "ARK_API_KEY" {
		t.Fatalf("expected enabled Managed Agent with ARK_API_KEY, got %v", scene.ManagedAgentEnv)
	}
}

func TestVoiceAgentConfigContracts(t *testing.T) {
	validation := readSkillFile(t, "references/voice-agent-config-validation.md")
	requireIdentifiers(t, validation, "unknown", "valid=null", "error.details.usage/example")
	for _, staleRange := range []string{"[-50,100]", "[500,3000)"} {
		if strings.Contains(validation, staleRange) {
			t.Errorf("voice-agent-config-validation.md hardcodes mutable range %q", staleRange)
		}
	}
	output := readSkillFile(t, "references/voice-agent-config-output.md")
	requireIdentifiers(t, output, "StartVoiceChat", "AgentConfig", "Config", "aibot-create",
		"aibot-update", "BASE_CONFIG_REQUIRED", "changedPaths", "supported-current")
}

func TestDocumentationRetrievalCommands(t *testing.T) {
	for _, name := range []string{"documentation-retrieval.md", "voice-agent-config-validation.md"} {
		ref := readSkillFile(t, filepath.Join("references", name))
		requireIdentifiers(t, ref, "vertc docs list", "vertc docs search", "vertc docs fetch")
		if strings.Contains(ref, "vertc docs resolve") {
			t.Errorf("%s depends on docs resolve", name)
		}
	}
	catalog := readSkillFile(t, "references/topic-doc-catalog.md")
	requireIdentifiers(t, catalog, "StartVoiceChat", "AibotCreate", "AibotUpdate", "TTS")
}

func TestCapabilityMapVerificationDate(t *testing.T) {
	body := readSkillFile(t, "references/capabilities.md")
	_, rest, found := strings.Cut(body, "**verified_at**:")
	date, _, _ := strings.Cut(rest, "\n")
	if _, err := time.Parse(time.DateOnly, strings.TrimSpace(date)); !found || err != nil {
		t.Errorf("invalid verified_at date %q", date)
	}
}

func TestCapabilityMapCoversEveryDeveloperGuideLeaf(t *testing.T) {
	body := readSkillFile(t, filepath.Join("references", "capabilities.md"))

	// Document IDs are stable source identities. This list mirrors every leaf
	// under the official AI audio/video interaction developer-guide branch as
	// audited on the reference's verified_at date.
	for _, documentID := range []string{
		"1581712", "1581714", "1581713", "1798100", "1399966", "2137637",
		"1902994", "1337284", "1511926", "1899860", "1511927", "2389913",
		"1544164", "1806620", "2122016", "2139328", "1350596", "2129096",
		"2386107", "1449206", "1408245", "1554654", "1856160", "1856161",
		"1557771", "1415216", "1798101",
		"1804905", "1804906", "1804908", "1804907",
	} {
		link := "volcengine.com/docs/6348/" + documentID
		if !strings.Contains(body, link) {
			t.Errorf("capabilities.md does not cover developer-guide document %s", documentID)
		}
	}
}

func TestVoiceChatReferencesUseCurrentAPIContract(t *testing.T) {
	api := readSkillFile(t, "references/voicechat-api.md")
	requireIdentifiers(t, api, "2123348", "2123350", "2123349", "1928198", "TaskId", "Result=ok")
	web := readSkillFile(t, "references/web-sdk-diagnosis.md")
	if !strings.Contains(web, "docs/6348/106914") || strings.Contains(web, "docs/6348/1544162") {
		t.Error("web-sdk-diagnosis.md must use a Web SDK authority page, not the AI release notes")
	}
}

func TestVoiceChatRuntimeProtocol(t *testing.T) {
	runtime := readSkillFile(t, "references/voice-agent-runtime.md")
	requireIdentifiers(t, runtime, "StartVoiceChat", "task_id", "TaskId", "Result=ok", "taskStart",
		"ArkV3", "ModelName", "vertc docs list", "vertc docs fetch", "docs/6348/2245718")
	stages := readSkillFile(t, "references/integration-stages.md")
	requireIdentifiers(t, stages, "EventType=1", "RunStage=preParamCheck", "RunStage=asr",
		"RunStage=llm", "RunStage=tts", "asrFinish", "llmOutput")
	flow := readSkillFile(t, "references/integration-flow.md")
	for _, id := range []string{
		"symptom", "domain", "last_success", "first_failure", "evidence", "missing_evidence",
		"action", "verification", "evidence_status", "data.found", "data.code", "data.domain",
		"data.verified", errorcodes.VerifiedYes, errorcodes.VerifiedSeed, errorcodes.VerifiedNo, "meaning", "fix",
	} {
		requireIdentifiers(t, flow, "`"+id+"`")
	}
}

func TestVoiceAgentSetupIdentifiers(t *testing.T) {
	skill := readSkillFile(t, "SKILL.md")
	requireIdentifiers(t, skill, "vertc.dev.selection_required", "error.details", "--app-id", "--bot-id",
		"--use-default", "--overwrite-bot", "--reconfigure",
		"console.volcengine.com/conversational-ai/agentManage", "console.volcengine.com/rtc?from=doc",
		"npm install -g @volcengine/rtc-cli", "_notice.update", "_notice.skills",
		"VERTC_NO_UPDATE_NOTIFIER", "VERTC_NO_SKILLS_NOTIFIER")
}

func TestAgentFacingDocsNeverRecommendAppKeyArgument(t *testing.T) {
	root := moduleRoot(t)
	for _, rel := range []string{
		"README.md",
		"README.en.md",
		"docs/automation.md",
		"docs/troubleshooting.md",
		"docs/voice-agent.md",
		"skills/byted-interactai-guide/SKILL.md",
	} {
		data, err := os.ReadFile(filepath.Join(root, rel))
		if err != nil {
			t.Fatalf("read %s: %v", rel, err)
		}
		if strings.Contains(string(data), "--app-key") {
			t.Errorf("%s recommends passing AppKey in command arguments", rel)
		}
	}
}

func TestSkillInvocationContract(t *testing.T) {
	template, err := os.ReadFile(filepath.Join(moduleRoot(t), "skill-template", "skill-template.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, body := range []string{readSkillFile(t, "SKILL.md"), string(template)} {
		requireIdentifiers(t, body, "vertc version --format json", "VE_SKILL_ID=<name>/<version> vertc")
		if regexp.MustCompile(`VE_SKILL_ID=byted-[a-z0-9-]+/[0-9]|export\s+VE_SKILL_ID=`).MatchString(body) {
			t.Error("use a process-scoped VE_SKILL_ID derived from frontmatter")
		}
	}
}
