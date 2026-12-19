package main

import (
	"bytes"
	"encoding/binary"
	"encoding/xml"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

const maxSkillBytes = 20000

var expectedEighteenSkills = []string{
	"ask-matt",
	"brainstorming",
	"brownfield-adoption",
	"code-review",
	"codebase-design",
	"domain-modeling",
	"executing-plans",
	"finishing-a-development-branch",
	"grilling",
	"improve-codebase-architecture",
	"prototype",
	"spec-driven-development",
	"subagent-driven-development",
	"systematic-debugging",
	"test-driven-development",
	"to-tickets",
	"using-git-worktrees",
	"verification-before-completion",
}

var forbiddenPrunedSkills = []string{
	"using-superpowers",
	"diagnosing-superpowers",
	"grill-me",
	"grill-with-docs",
	"wait-what",
	"implement",
	"tdd",
	"diagnosing-bugs",
	"teach",
}

func TestMultiHarnessManifestsAndLogo(t *testing.T) {
	root := fixturePluginRoot(t)

	type fullManifest struct {
		Name             string   `json:"name"`
		DisplayName      string   `json:"displayName"`
		Version          string   `json:"version"`
		Description      string   `json:"description"`
		Logo             string   `json:"logo"`
		SuggestedPrompts []string `json:"suggestedPrompts"`
	}

	var rootManifest fullManifest
	if err := readJSON(filepath.Join(root, "plugin.json"), &rootManifest); err != nil {
		t.Fatalf("read plugin.json: %v", err)
	}
	if rootManifest.Name != "spec-bbq" || rootManifest.Version != "0.7.0" {
		t.Fatalf("unexpected root manifest identity: %+v", rootManifest)
	}
	if len(rootManifest.Description) == 0 || len(rootManifest.Description) > 160 {
		t.Errorf("description length = %d, want 1..160", len(rootManifest.Description))
	}
	if len(rootManifest.SuggestedPrompts) < 1 || len(rootManifest.SuggestedPrompts) > 3 {
		t.Errorf("suggestedPrompts count = %d, want 1..3", len(rootManifest.SuggestedPrompts))
	}

	for _, rel := range []string{
		".codex-plugin/plugin.json",
		".claude-plugin/plugin.json",
	} {
		var m pluginManifest
		if err := readJSON(filepath.Join(root, filepath.FromSlash(rel)), &m); err != nil {
			t.Fatalf("read %s: %v", rel, err)
		}
		if m.Name != rootManifest.Name || m.Version != rootManifest.Version {
			t.Errorf("%s identity = %+v, want %s@%s", rel, m, rootManifest.Name, rootManifest.Version)
		}
	}

	logoPath := filepath.Join(root, filepath.FromSlash(rootManifest.Logo))
	header, err := os.ReadFile(logoPath)
	if err != nil {
		t.Fatalf("read logo %s: %v", logoPath, err)
	}
	pngMagic := []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}
	if len(header) < 24 || !bytes.Equal(header[:8], pngMagic) {
		t.Fatalf("logo %s is not a valid PNG", logoPath)
	}
	width := binary.BigEndian.Uint32(header[16:20])
	height := binary.BigEndian.Uint32(header[20:24])
	if width != height || width < 128 {
		t.Errorf("logo dimensions = %dx%d, want square >= 128x128", width, height)
	}

	for _, hookPath := range []string{"hooks.json", "hooks/hooks.json", "hooks/session-start"} {
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(hookPath))); err == nil {
			t.Errorf("invasive hook file %s must not exist", hookPath)
		}
	}
}

func TestEighteenCuratedSkillsAndByteBudget(t *testing.T) {
	root := fixturePluginRoot(t)
	skillsDir := filepath.Join(root, "skills")

	entries, err := os.ReadDir(skillsDir)
	if err != nil {
		t.Fatalf("read skills directory: %v", err)
	}

	var actual []string
	for _, entry := range entries {
		if entry.IsDir() {
			actual = append(actual, entry.Name())
		}
	}
	sort.Strings(actual)

	if len(actual) != len(expectedEighteenSkills) {
		t.Fatalf("skill count = %d (%v), want %d (%v)", len(actual), actual, len(expectedEighteenSkills), expectedEighteenSkills)
	}
	for i := range expectedEighteenSkills {
		if actual[i] != expectedEighteenSkills[i] {
			t.Errorf("skill[%d] = %q, want %q", i, actual[i], expectedEighteenSkills[i])
		}
	}

	for _, forbidden := range forbiddenPrunedSkills {
		if _, err := os.Stat(filepath.Join(skillsDir, forbidden)); err == nil {
			t.Errorf("pruned skill %q still exists in skills/", forbidden)
		}
	}

	frontmatterRe := regexp.MustCompile(`(?s)\A---\n(.*?)\n---\n`)
	nameRe := regexp.MustCompile(`(?m)^name:\s*([a-z0-9-]+)\s*$`)
	descRe := regexp.MustCompile(`(?m)^description:\s*(.+)$`)

	for _, skill := range actual {
		skillFile := filepath.Join(skillsDir, skill, "SKILL.md")
		data, err := os.ReadFile(skillFile)
		if err != nil {
			t.Errorf("read %s: %v", skillFile, err)
			continue
		}
		if len(data) >= maxSkillBytes {
			t.Errorf("skills/%s/SKILL.md size = %d bytes, exceeds compaction limit %d", skill, len(data), maxSkillBytes)
		}
		match := frontmatterRe.FindSubmatch(data)
		if match == nil {
			t.Errorf("skills/%s/SKILL.md missing YAML frontmatter", skill)
			continue
		}
		fm := string(match[1])
		nameMatch := nameRe.FindStringSubmatch(fm)
		if len(nameMatch) != 2 || nameMatch[1] != skill {
			t.Errorf("skills/%s/SKILL.md frontmatter name = %v, want %q", skill, nameMatch, skill)
		}
		descMatch := descRe.FindStringSubmatch(fm)
		if len(descMatch) != 2 || strings.TrimSpace(descMatch[1]) == "" {
			t.Errorf("skills/%s/SKILL.md missing non-empty description", skill)
		}
	}
}

func readSkillXML(data []byte) ([]byte, string, error) {
	if bytes.HasPrefix(data, []byte("---\n")) {
		_, body, found := bytes.Cut(data[4:], []byte("\n---\n"))
		if !found {
			return nil, "", io.ErrUnexpectedEOF
		}
		data = body
	}
	var root struct {
		XMLName xml.Name
		Body    []byte `xml:",innerxml"`
	}
	decoder := xml.NewDecoder(bytes.NewReader(data))
	if err := decoder.Decode(&root); err != nil {
		return nil, "", err
	}
	if len(bytes.TrimSpace(data[decoder.InputOffset():])) != 0 {
		return nil, "", &xml.SyntaxError{Msg: "unexpected content after the root element"}
	}

	var prose bytes.Buffer
	body := xml.NewDecoder(bytes.NewReader(root.Body))
	for {
		token, err := body.Token()
		if err == io.EOF {
			return prose.Bytes(), root.XMLName.Local, nil
		}
		if err != nil {
			return nil, "", err
		}
		if text, ok := token.(xml.CharData); ok {
			prose.Write(text)
		}
	}
}

func TestSkillDocumentsAreXML(t *testing.T) {
	root := fixturePluginRoot(t)
	for _, directory := range []string{"skills", filepath.Join("references", "harness-mappings")} {
		err := filepath.WalkDir(filepath.Join(root, directory), func(path string, entry os.DirEntry, walkErr error) error {
			if walkErr != nil || entry.IsDir() || filepath.Ext(path) != ".md" {
				return walkErr
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			expected := "document"
			if entry.Name() == "SKILL.md" {
				expected = "skill"
			}
			if _, actual, err := readSkillXML(data); err != nil || actual != expected {
				t.Errorf("%s: expected <%s>, got <%s> (%v)", path, expected, actual, err)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestSkillsKeepWritesBehindApproval(t *testing.T) {
	pluginRoot := fixturePluginRoot(t)
	checks := map[string][]string{
		"skills/spec-driven-development/SKILL.md": {
			"Get explicit user approval before running specify init",
			"Ask before writing any project artifact",
			"Keep reads and edits inside the selected project root",
			"Call spec_kit_project_status with that root and spec_kit_check_environment",
			"If a known submodule pin mismatch appears, stop",
		},
		"skills/brownfield-adoption/SKILL.md": {
			"Wait for explicit user approval before writing",
			"Do not modify application source code as part of migration",
			"The MCP tools in this plugin are read-only",
			"Brownfield version compatibility is known and true",
			"Before bootstrap, check whether .specify/ exists",
		},
	}
	for path, required := range checks {
		content, err := os.ReadFile(filepath.Join(pluginRoot, filepath.FromSlash(path)))
		if err != nil {
			t.Fatal(err)
		}
		prose, _, err := readSkillXML(content)
		if err != nil {
			t.Fatal(err)
		}
		text := strings.Join(strings.Fields(string(prose)), " ")
		for _, phrase := range required {
			if !strings.Contains(text, phrase) {
				t.Errorf("%s is missing required safety guidance %q", path, phrase)
			}
		}
	}
}

func TestSDDCompanionScriptsAndWorkspace(t *testing.T) {
	pluginRoot := fixturePluginRoot(t)
	scriptsDir := filepath.Join(pluginRoot, "skills", "subagent-driven-development", "scripts")

	repo := t.TempDir()
	runGit := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", repo}, args...)...)
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=Test",
			"GIT_AUTHOR_EMAIL=test@example.com",
			"GIT_COMMITTER_NAME=Test",
			"GIT_COMMITTER_EMAIL=test@example.com",
		)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v failed: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}

	runGit("init", "-b", "main")
	planPath := filepath.Join(repo, "PLAN.md")
	planContent := "# Test Plan\n\n### Task 1: Alpha\n\nImplement alpha.\n\n### Task 2: Beta\n\nImplement beta.\n"
	if err := os.WriteFile(planPath, []byte(planContent), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit("add", "PLAN.md")
	runGit("commit", "-m", "initial plan")
	baseSHA := runGit("rev-parse", "HEAD")

	wsCmd := exec.Command("bash", filepath.Join(scriptsDir, "sdd-workspace"), "-C", repo, planPath)
	wsOut, err := wsCmd.CombinedOutput()
	if err != nil {
		t.Fatalf("sdd-workspace failed: %v\n%s", err, wsOut)
	}
	wsDir := strings.TrimSpace(string(wsOut))
	if !strings.Contains(wsDir, filepath.Join(".bbq", "sdd", "PLAN")) {
		t.Errorf("workspace dir = %q, expected .bbq/sdd/PLAN", wsDir)
	}

	briefCmd := exec.Command("bash", filepath.Join(scriptsDir, "task-brief"), "-C", repo, planPath, "1")
	briefOut, err := briefCmd.CombinedOutput()
	if err != nil {
		t.Fatalf("task-brief failed: %v\n%s", err, briefOut)
	}
	briefPath := filepath.Join(wsDir, "task-1-brief.md")
	briefBytes, err := os.ReadFile(briefPath)
	if err != nil {
		t.Fatalf("read brief %s: %v", briefPath, err)
	}
	if !strings.Contains(string(briefBytes), "Task 1: Alpha") || strings.Contains(string(briefBytes), "Task 2: Beta") {
		t.Errorf("unexpected brief content:\n%s", briefBytes)
	}

	if err := os.WriteFile(filepath.Join(repo, "alpha.txt"), []byte("alpha\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit("add", "alpha.txt")
	runGit("commit", "-m", "feat: add alpha")
	headSHA := runGit("rev-parse", "HEAD")

	revFile := filepath.Join(wsDir, "review.diff")
	revCmd := exec.Command("bash", filepath.Join(scriptsDir, "review-package"), "-C", repo, planPath, baseSHA, headSHA, revFile)
	revOut, err := revCmd.CombinedOutput()
	if err != nil {
		t.Fatalf("review-package failed: %v\n%s", err, revOut)
	}
	revBytes, err := os.ReadFile(revFile)
	if err != nil {
		t.Fatalf("read review package %s: %v", revFile, err)
	}
	if !strings.Contains(string(revBytes), "feat: add alpha") || !strings.Contains(string(revBytes), "+alpha") {
		t.Errorf("unexpected review package content:\n%s", revBytes)
	}
}

func TestAgyPluginValidateIntegration(t *testing.T) {
	if !executableAvailable("agy") {
		t.Skip("agy CLI not on PATH")
	}
	root := fixturePluginRoot(t)
	cmd := exec.Command("agy", "plugin", "validate", root)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("agy plugin validate failed: %v\n%s", err, out)
	}
	output := string(out)
	if !strings.Contains(output, "skills 18") || !strings.Contains(output, "mcpServers 1") || !strings.Contains(output, "Validation passed") {
		t.Errorf("unexpected agy plugin validate output:\n%s", output)
	}
}

func TestNoDisabledModelInvocationAndOpenAIYAML(t *testing.T) {
	root := fixturePluginRoot(t)
	skillsDir := filepath.Join(root, "skills")

	for _, skill := range expectedEighteenSkills {
		skillMD := filepath.Join(skillsDir, skill, "SKILL.md")
		data, err := os.ReadFile(skillMD)
		if err != nil {
			t.Fatalf("read %s: %v", skillMD, err)
		}
		if strings.Contains(string(data), "disable-model-invocation: true") {
			t.Errorf("skills/%s/SKILL.md contains disable-model-invocation: true, which blocks model-driven pipeline chaining", skill)
		}

		openaiYAML := filepath.Join(skillsDir, skill, "agents", "openai.yaml")
		yamlData, err := os.ReadFile(openaiYAML)
		if err != nil {
			t.Errorf("skills/%s/agents/openai.yaml is missing: %v", skill, err)
			continue
		}
		yamlStr := string(yamlData)
		if !strings.Contains(yamlStr, "display_name:") || !strings.Contains(yamlStr, "short_description:") {
			t.Errorf("skills/%s/agents/openai.yaml missing display_name or short_description", skill)
		}
		if strings.Contains(yamlStr, "allow_implicit_invocation: false") {
			t.Errorf("skills/%s/agents/openai.yaml sets allow_implicit_invocation: false, blocking implicit model routing", skill)
		}
	}
}

func TestNoStaleOrBrokenSkillCrossReferences(t *testing.T) {
	root := fixturePluginRoot(t)
	skillsDir := filepath.Join(root, "skills")

	forbiddenSubstrings := []string{
		"../using-superpowers",
		"requesting-code-review",
		"superpowers:writing-plans",
		"/setup-matt-pocock-skills",
		".superpowers/",
	}

	err := filepath.WalkDir(skillsDir, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil || entry.IsDir() {
			return walkErr
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		content := string(data)
		rel, _ := filepath.Rel(root, path)
		for _, bad := range forbiddenSubstrings {
			if strings.Contains(content, bad) {
				t.Errorf("%s contains stale/broken reference %q", rel, bad)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestUsageDocumentation(t *testing.T) {
	root := fixturePluginRoot(t)
	usagePath := filepath.Join(root, "docs", "USAGE.md")
	data, err := os.ReadFile(usagePath)
	if err != nil {
		t.Fatalf("read docs/USAGE.md: %v", err)
	}
	content := string(data)

	requiredTokens := []string{
		"spec_kit_plugin_info",
		"spec_kit_check_environment",
		"spec_kit_project_status",
		"spec_kit_workflow_source",
		"task-brief",
		"review-package",
		"sdd-workspace",
		"sdd-repo",
		"task-start",
		"task-done",
		"find-polluter.sh",
		"start-server.sh",
		"Workflows",
		"Pipelines",
		"Shortcuts",
		"bbq discover",
		"bbq ideate",
		"bbq ship",
		"bbq fix",
		"bbq adopt",
		"bbq extend",
		"bbq deepen",
	}
	requiredTokens = append(requiredTokens, expectedEighteenSkills...)

	for _, token := range requiredTokens {
		if !strings.Contains(content, token) {
			t.Errorf("USAGE.md is missing required reference %q", token)
		}
	}
}
