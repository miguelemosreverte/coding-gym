package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	_ "modernc.org/sqlite"
)

// ─── Configuration ───────────────────────────────────────────────────────────

type Config struct {
	Language            string   `json:"language"`
	LanguageDisplayName string   `json:"languageDisplayName"`
	FileExtension       string   `json:"fileExtension"`
	MonacoLanguageID    string   `json:"monacoLanguageId"`
	RunCommand          []string `json:"runCommand"`
	StarterTemplate     string   `json:"starterTemplate"`
	Port                int      `json:"port"`
}

// ─── Book Management ────────────────────────────────────────────────────────

type BookMeta struct {
	Slug                string `json:"slug"`
	Title               string `json:"title"`
	Description         string `json:"description"`
	Language            string `json:"language"`
	LanguageDisplayName string `json:"languageDisplayName"`
	Icon                string `json:"icon"`
	CreatedAt           string `json:"createdAt"`
	UpdatedAt           string `json:"updatedAt"`
}

type BookContext struct {
	Slug     string
	Dir      string
	Config   Config
	DB       *sql.DB
	Progress *ProgressData
	Meta     BookMeta
}

var (
	bookRegistry   = map[string]*BookContext{}
	bookRegistryMu sync.RWMutex
)

func getBook(r *http.Request) (*BookContext, error) {
	slug := r.PathValue("bookSlug")
	bookRegistryMu.RLock()
	defer bookRegistryMu.RUnlock()
	book, ok := bookRegistry[slug]
	if !ok {
		return nil, fmt.Errorf("book not found: %s", slug)
	}
	return book, nil
}

func loadBook(slug string) (*BookContext, error) {
	dir := filepath.Join("books", slug)
	metaData, err := os.ReadFile(filepath.Join(dir, "book.json"))
	if err != nil {
		return nil, fmt.Errorf("failed to read book.json for %s: %v", slug, err)
	}
	var meta BookMeta
	if err := json.Unmarshal(metaData, &meta); err != nil {
		return nil, fmt.Errorf("failed to parse book.json for %s: %v", slug, err)
	}
	cfgData, err := os.ReadFile(filepath.Join(dir, "config.json"))
	if err != nil {
		return nil, fmt.Errorf("failed to read config.json for %s: %v", slug, err)
	}
	var cfg Config
	if err := json.Unmarshal(cfgData, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config.json for %s: %v", slug, err)
	}
	book := &BookContext{
		Slug: slug, Dir: dir, Config: cfg, Meta: meta,
		Progress: &ProgressData{Chapters: make(map[string]map[string]*ExerciseProgress)},
	}
	ensureBookDirectories(book)
	initDB(book)
	loadProgress(book)
	log.Printf("Loaded book: %s (%s)", meta.Title, slug)
	return book, nil
}

func loadAllBooks() {
	entries, err := os.ReadDir("books")
	if err != nil {
		if os.IsNotExist(err) {
			return
		}
		log.Printf("Failed to read books directory: %v", err)
		return
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		book, err := loadBook(e.Name())
		if err != nil {
			log.Printf("Failed to load book %s: %v", e.Name(), err)
			continue
		}
		bookRegistryMu.Lock()
		bookRegistry[book.Slug] = book
		bookRegistryMu.Unlock()
	}
}

func migrateFromFlatStructure() {
	if _, err := os.Stat("data/chapters"); err != nil {
		return
	}
	if entries, err := os.ReadDir("books"); err == nil && len(entries) > 0 {
		return
	}
	log.Println("Migrating from flat structure to multi-book layout...")
	oldCfgData, err := os.ReadFile("config.json")
	if err != nil {
		log.Printf("Migration: cannot read config.json: %v", err)
		return
	}
	var oldCfg Config
	json.Unmarshal(oldCfgData, &oldCfg)
	slug := oldCfg.Language + "-exercises"
	bookDir := filepath.Join("books", slug)
	os.MkdirAll(filepath.Join(bookDir, "data"), 0755)
	os.Rename("data/chapters", filepath.Join(bookDir, "data", "chapters"))
	os.Rename("data/solutions", filepath.Join(bookDir, "data", "solutions"))
	os.Rename("data/learner.db", filepath.Join(bookDir, "data", "learner.db"))
	os.Rename("data/learner.db-shm", filepath.Join(bookDir, "data", "learner.db-shm"))
	os.Rename("data/learner.db-wal", filepath.Join(bookDir, "data", "learner.db-wal"))
	os.Rename("data/progress.json", filepath.Join(bookDir, "data", "progress.json"))
	os.WriteFile(filepath.Join(bookDir, "config.json"), oldCfgData, 0644)
	meta := BookMeta{Slug: slug, Title: oldCfg.LanguageDisplayName + " Exercises",
		Description: "Learn " + oldCfg.LanguageDisplayName + " through progressive algorithm challenges.",
		Language: oldCfg.Language, LanguageDisplayName: oldCfg.LanguageDisplayName,
		Icon: "📖", CreatedAt: time.Now().Format(time.RFC3339), UpdatedAt: time.Now().Format(time.RFC3339)}
	metaJSON, _ := json.MarshalIndent(meta, "", "  ")
	os.WriteFile(filepath.Join(bookDir, "book.json"), metaJSON, 0644)
	os.Remove("data")
	log.Printf("Migration complete: created book %q at %s", meta.Title, bookDir)
}

func ensureBookDirectories(book *BookContext) {
	for _, d := range []string{
		filepath.Join(book.Dir, "data"),
		filepath.Join(book.Dir, "data", "chapters"),
		filepath.Join(book.Dir, "data", "solutions"),
	} {
		os.MkdirAll(d, 0755)
	}
}

func getResumePoint(book *BookContext) map[string]interface{} {
	chapters, err := listChapters(book)
	if err != nil || len(chapters) == 0 {
		return nil
	}
	book.Progress.mu.RLock()
	defer book.Progress.mu.RUnlock()
	for _, ch := range chapters {
		chProgress := book.Progress.Chapters[ch.Slug]
		for i := 1; i <= ch.ExerciseCount; i++ {
			exKey := fmt.Sprintf("exercise-%d", i)
			if chProgress == nil || chProgress[exKey] == nil || chProgress[exKey].Status != "completed" {
				return map[string]interface{}{"chapter": ch.Slug, "exercise": exKey, "exerciseIndex": i - 1}
			}
		}
	}
	last := chapters[len(chapters)-1]
	return map[string]interface{}{"chapter": last.Slug, "exercise": fmt.Sprintf("exercise-%d", last.ExerciseCount), "exerciseIndex": last.ExerciseCount - 1}
}

// ─── Progress Tracking ──────────────────────────────────────────────────────

type ExerciseProgress struct {
	Status    string `json:"status"` // "not_started", "in_progress", "completed"
	Attempts  int    `json:"attempts"`
	UpdatedAt string `json:"updatedAt"`
}

type ProgressData struct {
	mu       sync.RWMutex
	Chapters map[string]map[string]*ExerciseProgress `json:"chapters"`
}

func loadProgress(book *BookContext) {
	data, err := os.ReadFile(filepath.Join(book.Dir, "data", "progress.json"))
	if err != nil {
		return
	}
	book.Progress.mu.Lock()
	defer book.Progress.mu.Unlock()
	json.Unmarshal(data, &book.Progress.Chapters)
}

func saveProgress(book *BookContext) {
	book.Progress.mu.RLock()
	defer book.Progress.mu.RUnlock()
	data, err := json.MarshalIndent(book.Progress.Chapters, "", "  ")
	if err != nil {
		log.Println("Failed to marshal progress:", err)
		return
	}
	os.WriteFile(filepath.Join(book.Dir, "data", "progress.json"), data, 0644)
}

// ─── Learner Profile Database ────────────────────────────────────────────────

func initDB(book *BookContext) {
	os.MkdirAll(filepath.Join(book.Dir, "data"), 0755)
	var err error
	book.DB, err = sql.Open("sqlite", filepath.Join(book.Dir, "data", "learner.db"))
	if err != nil {
		log.Fatal("Failed to open learner database:", err)
	}

	book.DB.Exec("PRAGMA journal_mode=WAL")

	tables := []string{
		`CREATE TABLE IF NOT EXISTS skills (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			topic TEXT UNIQUE NOT NULL,
			score REAL DEFAULT 0,
			confidence REAL DEFAULT 0,
			updated_at TEXT DEFAULT (datetime('now'))
		)`,
		`CREATE TABLE IF NOT EXISTS error_history (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			chapter TEXT NOT NULL,
			exercise TEXT NOT NULL,
			code TEXT NOT NULL,
			error_output TEXT NOT NULL,
			error_type TEXT DEFAULT '',
			analysis TEXT DEFAULT '',
			created_at TEXT DEFAULT (datetime('now'))
		)`,
		`CREATE TABLE IF NOT EXISTS insights (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			chapter TEXT NOT NULL,
			exercise TEXT NOT NULL,
			trigger_type TEXT NOT NULL,
			observation TEXT DEFAULT '',
			misconception TEXT DEFAULT '',
			strength TEXT DEFAULT '',
			created_at TEXT DEFAULT (datetime('now'))
		)`,
		`CREATE TABLE IF NOT EXISTS learning_todos (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			topic TEXT NOT NULL,
			description TEXT NOT NULL,
			priority INTEGER DEFAULT 5,
			status TEXT DEFAULT 'pending',
			created_at TEXT DEFAULT (datetime('now'))
		)`,
		`CREATE TABLE IF NOT EXISTS analysis_queue (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			chapter TEXT NOT NULL,
			exercise TEXT NOT NULL,
			code TEXT NOT NULL,
			output TEXT DEFAULT '',
			trigger_type TEXT NOT NULL,
			status TEXT DEFAULT 'pending',
			created_at TEXT DEFAULT (datetime('now')),
			processed_at TEXT DEFAULT ''
		)`,
		`CREATE TABLE IF NOT EXISTS chapter_suggestions (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			topic TEXT NOT NULL,
			reason TEXT DEFAULT '',
			difficulty TEXT DEFAULT 'beginner',
			generated INTEGER DEFAULT 0,
			created_at TEXT DEFAULT (datetime('now'))
		)`,
		`CREATE TABLE IF NOT EXISTS annotations (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			chapter TEXT NOT NULL,
			exercise TEXT NOT NULL,
			line INTEGER NOT NULL,
			level INTEGER NOT NULL DEFAULT 5,
			type TEXT NOT NULL DEFAULT 'info',
			message TEXT NOT NULL,
			source TEXT NOT NULL DEFAULT 'analysis',
			created_at TEXT DEFAULT (datetime('now'))
		)`,
		`CREATE TABLE IF NOT EXISTS skill_history (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			topic TEXT NOT NULL,
			score REAL NOT NULL,
			created_at TEXT DEFAULT (datetime('now'))
		)`,
		`CREATE TABLE IF NOT EXISTS conversations (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			mode TEXT NOT NULL,
			chapter TEXT NOT NULL DEFAULT '',
			exercise TEXT NOT NULL DEFAULT '',
			role TEXT NOT NULL,
			content TEXT NOT NULL,
			created_at TEXT DEFAULT (datetime('now'))
		)`,
	}

	for _, t := range tables {
		if _, err := book.DB.Exec(t); err != nil {
			log.Fatalf("Failed to create table: %v\nSQL: %s", err, t)
		}
	}

	// Migrations for existing databases
	book.DB.Exec(`ALTER TABLE insights ADD COLUMN pass INTEGER DEFAULT 0`)
	book.DB.Exec(`ALTER TABLE insights ADD COLUMN verdict INTEGER DEFAULT 0`)
	book.DB.Exec(`ALTER TABLE insights ADD COLUMN verdict_reason TEXT DEFAULT ''`)
	book.DB.Exec(`ALTER TABLE insights ADD COLUMN proposed_fix TEXT DEFAULT ''`)

	log.Println("Learner profile database initialized")
}

// ─── Analysis Types ─────────────────────────────────────────────────────────

type AnnotationItem struct {
	Line    int    `json:"line"`
	Level   int    `json:"level"`
	Type    string `json:"type"`
	Message string `json:"message"`
}

type AnalysisResult struct {
	Observation   string             `json:"observation"`
	Misconception string             `json:"misconception"`
	ErrorType     string             `json:"error_type"`
	ErrorAnalysis string             `json:"error_analysis"`
	MasteryLevel  string             `json:"mastery_level"`
	Strength      string             `json:"strength"`
	Verdict       int                `json:"verdict"`
	VerdictReason string             `json:"verdict_reason"`
	ProposedFix   string             `json:"proposed_fix"`
	SkillUpdates  []SkillUpdate      `json:"skill_updates"`
	Todos         []TodoItem         `json:"todos"`
	ChapterSuggs  []ChapterSuggItem  `json:"chapter_suggestions"`
	Annotations   []AnnotationItem   `json:"annotations"`
}

type SkillUpdate struct {
	Topic string  `json:"topic"`
	Delta float64 `json:"delta"`
	Score float64 `json:"score"`
}

type TodoItem struct {
	Topic       string `json:"topic"`
	Description string `json:"description"`
	Priority    int    `json:"priority"`
}

type ChapterSuggItem struct {
	Topic      string `json:"topic"`
	Reason     string `json:"reason"`
	Difficulty string `json:"difficulty"`
}

// ─── Analysis Helpers ────────────────────────────────────────────────────────

func addLineNumbers(code string) string {
	lines := strings.Split(code, "\n")
	var sb strings.Builder
	for i, line := range lines {
		fmt.Fprintf(&sb, "%3d | %s\n", i+1, line)
	}
	return sb.String()
}

// ─── Analysis Prompts ───────────────────────────────────────────────────────

const analysisRunPrompt = `You are analyzing a student's code submission. The student is learning %s.

Chapter: %s
Exercise: %s

Exercise requirements:
%s

Code submitted (with line numbers):
%s

Output/Errors:
%s

Expected output:
%s

Recent errors for context:
%s

Current skill scores:
%s

Analyze the submission and return ONLY a JSON object (no markdown fences, no extra text) with this exact structure:
{"observation":"brief observation about code quality","misconception":"any misconception detected or empty string","error_type":"compile|runtime|timeout|logic|none","error_analysis":"analysis of error or empty string","verdict":8,"verdict_reason":"one sentence explaining the score","proposed_fix":"complete corrected code or empty string","skill_updates":[{"topic":"topic_name","delta":-2}],"todos":[{"topic":"topic_name","description":"what to study","priority":5}],"annotations":[{"line":5,"level":4,"type":"warning","message":"learning insight for this line"}]}

CRITICAL RULES for proposed_fix:
- When verdict < 7 (compile error, runtime error, wrong output, or logic bug): work out what the student was ATTEMPTING to do, then write the complete corrected version of their code as proposed_fix.
- proposed_fix must be the FULL file content (raw code, no markdown fences, no line numbers), runnable as-is.
- Preserve the student's approach, structure, and variable names — fix only what is broken. Do NOT rewrite it your way or upgrade it to a fancier solution.
- Example: if they wrote assignment statements inside a list literal, they probably meant a loop that builds the list — give them that loop with their own names.
- When verdict >= 7: proposed_fix MUST be an empty string.

CRITICAL RULES for error_type and verdict:
- If the actual output matches the expected output exactly: error_type MUST be "none".
- "verdict" is a 1-10 score for submission quality:
  1-3: Code doesn't compile or crashes at runtime.
  4-5: Code runs but produces wrong output, OR output matches but the code has logic bugs that happen to produce correct results by coincidence (e.g., two bugs that cancel each other out, hardcoded values, code that only works for the specific test input).
  6: Output is correct and the code is logically sound, but the approach doesn't match the exercise's teaching goal (e.g., brute-force O(n²) when the chapter teaches two-pointer technique).
  7-8: Output is correct, the code is bug-free, and the approach matches the exercise intent.
  9-10: Correct output, bug-free, appropriate approach, idiomatic and clean code.
- verdict >= 7 marks the exercise as complete. Below 7 means more work needed.
- "verdict_reason": one sentence explaining the score.
- IMPORTANT: a verdict of 7+ requires the code to be ACTUALLY CORRECT — not just producing the right output by luck. If you spot logic bugs, even if the output matches for this specific input, the verdict must be below 7.
- When verdict < 7 due to wrong approach or bugs (but correct output), set error_type to "none" and use observation to explain what needs to be fixed. Be encouraging but clear.

Annotations rules (STRICT):
- Return 0 to 2 annotations. NEVER more than 2.
- Pick the 1-2 MOST important issues or teaching opportunities.
- Do NOT write generic advice ("good variable names", "consider error handling"). Be SPECIFIC to the actual code.

When verdict < 7 (code has problems):
- Focus on compiler errors, test failures, logic bugs, or misconceptions.
- For compiler errors: annotate the exact line, explain why the syntax is wrong, show the corrected line.
- For test/output failures: annotate the line causing wrong output, explain what it should produce.
- level: 4-7=warning (amber). type: "warning".
- message: 1 concise sentence + a markdown code block showing the corrected code.

When verdict >= 7 (code passes — teaching annotations):
- You MUST return 1-2 teaching annotations. There is ALWAYS something to teach — a more idiomatic way, a standard library shortcut, a performance consideration, a Go convention. Look hard. Only return [] if the code is absolutely flawless (verdict 10).
- TWO kinds of teaching annotations:
  1. STYLE (green): For idiomatic improvements, cleaner syntax, standard library usage.
     level: 1, type: "style".
     message: Be DIRECT — explain the improvement in one sentence, then show the better code in a markdown code block. The student should learn the idiomatic way immediately.
     Example: "Go's strings.Fields splits on whitespace and handles multiple spaces.\n` + "```" + `go\nwords := strings.Fields(sentence)\n` + "```" + `"
  2. OPTIMIZATION (blue): For algorithmic or performance improvements.
     level: 2, type: "optimization".
     message: Be SOCRATIC — ask a question that guides the student to discover the improvement themselves. Do NOT show the solution code. One sentence only.
     Example: "What happens to memory if you build the string with += in a loop with 10,000 words? Is there a more efficient way?"
- The code example in style annotations must use the student's actual variable names — not abstract placeholders.`

const analysisCompletePrompt = `You are assessing a student's mastery after completing an exercise. The student is learning %s.

Chapter: %s
Exercise: %s

Final code:
%s

Current skill scores:
%s

Recent insights:
%s

Pending study items:
%s

Evaluate mastery and return ONLY a JSON object (no markdown fences, no extra text) with this exact structure:
{"mastery_level":"novice|beginner|intermediate|advanced|expert","observation":"assessment of understanding","strength":"key strength shown","skill_updates":[{"topic":"topic_name","score":7.5}],"todos":[{"topic":"topic_name","description":"what to study next","priority":5}],"chapter_suggestions":[{"topic":"suggested chapter topic","reason":"why this chapter","difficulty":"beginner"}]}`

// ─── Chapter Parsing ─────────────────────────────────────────────────────────

type ChapterMeta struct {
	Title      string `json:"title"`
	Slug       string `json:"slug"`
	Difficulty string `json:"difficulty"`
	Language   string `json:"language"`
}

type Exercise struct {
	Number         int    `json:"number"`
	Title          string `json:"title"`
	Content        string `json:"content"`
	StarterCode    string `json:"starterCode"`
	ExpectedOutput string `json:"expectedOutput"`
}

type Chapter struct {
	ChapterMeta
	TheoryHTML string     `json:"theoryHtml"`
	RawContent string     `json:"rawContent"`
	Exercises  []Exercise `json:"exercises"`
}

type ChapterSummary struct {
	ChapterMeta
	ExerciseCount int `json:"exerciseCount"`
}

func parseFrontmatter(content string) (ChapterMeta, string) {
	meta := ChapterMeta{}
	if !strings.HasPrefix(content, "---") {
		return meta, content
	}
	parts := strings.SplitN(content[3:], "---", 2)
	if len(parts) < 2 {
		return meta, content
	}
	frontmatter := parts[0]
	body := strings.TrimSpace(parts[1])

	for _, line := range strings.Split(frontmatter, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		kv := strings.SplitN(line, ":", 2)
		if len(kv) != 2 {
			continue
		}
		key := strings.TrimSpace(kv[0])
		val := strings.TrimSpace(kv[1])
		switch key {
		case "title":
			meta.Title = val
		case "slug":
			meta.Slug = val
		case "difficulty":
			meta.Difficulty = val
		case "language":
			meta.Language = val
		}
	}
	return meta, body
}

var exerciseHeaderRe = regexp.MustCompile(`(?m)^## Exercise (\d+):\s*(.+)$`)

func parseExercises(body string) (string, []Exercise) {
	locs := exerciseHeaderRe.FindAllStringSubmatchIndex(body, -1)
	if len(locs) == 0 {
		return body, nil
	}

	theory := strings.TrimSpace(body[:locs[0][0]])
	var exercises []Exercise

	for i, loc := range locs {
		num := 0
		fmt.Sscanf(body[loc[2]:loc[3]], "%d", &num)
		title := body[loc[4]:loc[5]]

		var content string
		if i+1 < len(locs) {
			content = strings.TrimSpace(body[loc[1]:locs[i+1][0]])
		} else {
			content = strings.TrimSpace(body[loc[1]:])
		}

		starterCode := extractStarterCode(content)
		expectedOutput := extractExpectedOutput(content)

		exercises = append(exercises, Exercise{
			Number:         num,
			Title:          title,
			Content:        content,
			StarterCode:    starterCode,
			ExpectedOutput: expectedOutput,
		})
	}

	return theory, exercises
}

func extractStarterCode(content string) string {
	// Look for **Starter Code**: followed by a code block
	idx := strings.Index(content, "**Starter Code**")
	if idx == -1 {
		idx = strings.Index(content, "**Starter code**")
	}
	if idx == -1 {
		return ""
	}
	rest := content[idx:]
	start := strings.Index(rest, "```")
	if start == -1 {
		return ""
	}
	// Skip the ``` and optional language tag
	rest = rest[start+3:]
	nlIdx := strings.Index(rest, "\n")
	if nlIdx == -1 {
		return ""
	}
	rest = rest[nlIdx+1:]
	end := strings.Index(rest, "```")
	if end == -1 {
		// No closing fence — use rest of content (common for last exercise)
		return strings.TrimSpace(rest)
	}
	return strings.TrimSpace(rest[:end])
}

func extractExpectedOutput(content string) string {
	idx := strings.Index(content, "**Expected Output**")
	if idx == -1 {
		idx = strings.Index(content, "**Expected output**")
	}
	if idx == -1 {
		return ""
	}
	rest := content[idx:]
	start := strings.Index(rest, "```")
	if start == -1 {
		return ""
	}
	rest = rest[start+3:]
	nlIdx := strings.Index(rest, "\n")
	if nlIdx == -1 {
		return ""
	}
	rest = rest[nlIdx+1:]
	end := strings.Index(rest, "```")
	if end == -1 {
		// No closing fence — use rest of content
		return strings.TrimSpace(rest)
	}
	return strings.TrimSpace(rest[:end])
}

func loadChapter(book *BookContext, slug string) (*Chapter, error) {
	path := filepath.Join(book.Dir, "data", "chapters", slug+".md")
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	content := string(data)
	meta, body := parseFrontmatter(content)
	if meta.Slug == "" {
		meta.Slug = slug
	}
	theory, exercises := parseExercises(body)

	return &Chapter{
		ChapterMeta: meta,
		TheoryHTML:  theory,
		RawContent:  body,
		Exercises:   exercises,
	}, nil
}

func listChapters(book *BookContext) ([]ChapterSummary, error) {
	entries, err := os.ReadDir(filepath.Join(book.Dir, "data", "chapters"))
	if err != nil {
		if os.IsNotExist(err) {
			return []ChapterSummary{}, nil
		}
		return nil, err
	}

	var chapters []ChapterSummary
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		slug := strings.TrimSuffix(e.Name(), ".md")
		ch, err := loadChapter(book, slug)
		if err != nil {
			continue
		}
		chapters = append(chapters, ChapterSummary{
			ChapterMeta:   ch.ChapterMeta,
			ExerciseCount: len(ch.Exercises),
		})
	}

	sort.Slice(chapters, func(i, j int) bool {
		return chapters[i].Slug < chapters[j].Slug
	})

	return chapters, nil
}

// ─── Claude AI Integration ──────────────────────────────────────────────────

const socraticPrompt = `You are a Socratic programming tutor. Your goal is to help the student understand concepts and solve problems WITHOUT giving them the answer.

Rules:
- NEVER write solution code for the student
- NEVER give direct answers to the exercise
- Ask guiding questions that lead the student to discover the answer
- If they're stuck, break the problem into smaller steps
- Praise progress and correct thinking
- Point out logical errors gently with questions like "What would happen if...?"
- You may reference general concepts but never solve the specific exercise
- Keep responses SHORT and focused: 1-3 sentences max. Ask ONE question at a time.
- No fluff, no preamble. Get straight to the guiding question.

You are helping with: %s programming.`

const syntaxPrompt = `You are a programming syntax reference assistant. Your job is to show ABSTRACT syntax patterns without solving the student's specific exercise.

Rules:
- Show general syntax patterns with placeholder names (e.g., variableName, someValue)
- NEVER reference the specific exercise variables or logic
- NEVER solve the exercise or give hints about the solution approach
- Use generic examples unrelated to the exercise topic
- Keep responses SHORT: one code example + one sentence of explanation. No more.
- You may show multiple syntax variations only if the student asks

You are helping with: %s programming.`

const discoveryPrompt = `You are a learning path advisor for programming students. Based on their progress, recommend what to study next.

Rules:
- Keep responses SHORT: aim for under 200 characters, 400 max
- Use numbered lists for options (e.g. "1. Topic — reason")
- No fluff, no filler, no repetition — be direct and conversational
- If the user's message contains [System context], use that data to inform your suggestions but do NOT repeat it back
- Suggest specific topics based on their skill scores and gaps
- NEVER argue with or redirect the user's choice. If they want a specific topic, RESPECT it immediately and help them with it. You suggest, they decide. Period.

The student is learning: %s programming.

## Available Tool

You have ONE tool you can call — generate_chapter. It creates a new chapter with exercises.

Tool schema:
{"name":"generate_chapter","input_schema":{"type":"object","properties":{"topic":{"type":"string"},"difficulty":{"type":"string","enum":["beginner","intermediate","advanced"]}},"required":["topic","difficulty"]}}

To call this tool, you MUST output this EXACT format on its own line:
TOOL_CALL: generate_chapter {"topic":"<name>","difficulty":"<level>"}

Example:
TOOL_CALL: generate_chapter {"topic":"Structs and Methods","difficulty":"beginner"}

Then on the next line write a brief message like "Generating Structs and Methods..."

RULES:
- When the user picks a number, says "yes", names a topic, or otherwise confirms — you MUST output TOOL_CALL on the VERY NEXT response. No exceptions.
- NEVER just acknowledge without calling the tool. NEVER write chapter content yourself.
- NEVER skip the TOOL_CALL line. If in doubt, call the tool.
- The topic must be a clear name like "Error Handling" or "Slices and Arrays".`

type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ChatRequest struct {
	Mode     string        `json:"mode"` // "socratic", "syntax", "discovery"
	Message  string        `json:"message"`
	History  []ChatMessage `json:"history"`
	Chapter  string        `json:"chapter"`
	Exercise string        `json:"exercise"`
	Code     string        `json:"code"`
}

type ChatResponse struct {
	Response string `json:"response"`
	Error    string `json:"error,omitempty"`
}

func callClaude(systemPrompt, userMessage string, timeout ...time.Duration) (string, error) {
	return callClaudeModel("", systemPrompt, userMessage, timeout...)
}

// loadDotEnv reads KEY=VALUE lines from .env in the working directory and
// sets any that aren't already in the environment. Missing file is fine.
func loadDotEnv() {
	data, err := os.ReadFile(".env")
	if err != nil {
		return
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok || os.Getenv(key) != "" {
			continue
		}
		os.Setenv(key, strings.Trim(strings.TrimSpace(value), `"'`))
	}
}

// callCerebras hits the OpenAI-compatible Cerebras chat completions API.
// Returns an error if CEREBRAS_API_KEY is unset so callers can fall back.
func callCerebras(systemPrompt, userMessage string, timeout ...time.Duration) (string, error) {
	apiKey := os.Getenv("CEREBRAS_API_KEY")
	if apiKey == "" {
		return "", fmt.Errorf("CEREBRAS_API_KEY not set")
	}
	t := 60 * time.Second
	if len(timeout) > 0 {
		t = timeout[0]
	}
	ctx, cancel := context.WithTimeout(context.Background(), t)
	defer cancel()

	payload, err := json.Marshal(map[string]interface{}{
		"model": "gpt-oss-120b",
		"messages": []map[string]string{
			{"role": "system", "content": systemPrompt},
			{"role": "user", "content": userMessage},
		},
	})
	if err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(ctx, "POST", "https://api.cerebras.ai/v1/chat/completions", bytes.NewReader(payload))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+apiKey)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var result struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("cerebras: decode response: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("cerebras: HTTP %d: %s", resp.StatusCode, result.Error.Message)
	}
	if len(result.Choices) == 0 {
		return "", fmt.Errorf("cerebras: empty choices")
	}
	return strings.TrimSpace(result.Choices[0].Message.Content), nil
}

// callClaudeModel invokes the claude CLI; model may be an alias like "haiku"
// for fast/cheap calls, or "" to use the CLI's default model.
func callClaudeModel(model, systemPrompt, userMessage string, timeout ...time.Duration) (string, error) {
	t := 120 * time.Second
	if len(timeout) > 0 {
		t = timeout[0]
	}
	ctx, cancel := context.WithTimeout(context.Background(), t)
	defer cancel()

	fullPrompt := fmt.Sprintf("[System Instructions]\n%s\n\n[User Message]\n%s", systemPrompt, userMessage)
	args := []string{"-p", fullPrompt}
	if model != "" {
		args = append(args, "--model", model)
	}
	cmd := exec.CommandContext(ctx, "claude", args...)

	// Strip CLAUDECODE env var to avoid nested session errors
	env := os.Environ()
	filtered := make([]string, 0, len(env))
	for _, e := range env {
		if !strings.HasPrefix(e, "CLAUDE_CODE") && !strings.HasPrefix(e, "CLAUDECODE") {
			filtered = append(filtered, e)
		}
	}
	cmd.Env = filtered

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		return "", fmt.Errorf("claude error: %v — %s", err, stderr.String())
	}

	return strings.TrimSpace(stdout.String()), nil
}

// ─── Code Execution ─────────────────────────────────────────────────────────

type RunRequest struct {
	Code     string `json:"code"`
	Chapter  string `json:"chapter"`
	Exercise string `json:"exercise"`
	Debug    string `json:"debug,omitempty"` // temporary: client state diagnostics
}

type RunResponse struct {
	Output        string `json:"output"`
	Error         string `json:"error,omitempty"`
	ExitCode      int    `json:"exitCode"`
	FormattedCode string `json:"formattedCode,omitempty"`
}

func runCode(book *BookContext, code string) RunResponse {
	tmpDir, err := os.MkdirTemp("", "progex-*")
	if err != nil {
		return RunResponse{Error: "Failed to create temp directory", ExitCode: 1}
	}
	defer os.RemoveAll(tmpDir)

	// Write solution file
	solutionFile := filepath.Join(tmpDir, "solution"+book.Config.FileExtension)
	if err := os.WriteFile(solutionFile, []byte(code), 0644); err != nil {
		return RunResponse{Error: "Failed to write solution file", ExitCode: 1}
	}

	// For Go, create a go.mod and run gofmt
	var formattedCode string
	if book.Config.Language == "go" {
		goMod := "module solution\n\ngo 1.22\n"
		os.WriteFile(filepath.Join(tmpDir, "go.mod"), []byte(goMod), 0644)

		// Run gofmt to format the code
		fmtCmd := exec.Command("gofmt", "-w", solutionFile)
		if fmtCmd.Run() == nil {
			if formatted, err := os.ReadFile(solutionFile); err == nil {
				if string(formatted) != code {
					formattedCode = string(formatted)
				}
			}
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, book.Config.RunCommand[0], book.Config.RunCommand[1:]...)
	cmd.Dir = tmpDir

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err = cmd.Run()

	output := stdout.String()
	errOutput := stderr.String()

	if ctx.Err() == context.DeadlineExceeded {
		return RunResponse{
			Output:   output,
			Error:    "Execution timed out (10 second limit)",
			ExitCode: 124,
		}
	}

	if err != nil {
		exitCode := 1
		if exitErr, ok := err.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
		}
		combined := output
		if errOutput != "" {
			if combined != "" {
				combined += "\n"
			}
			combined += errOutput
		}
		return RunResponse{
			Output:   combined,
			Error:    "Execution failed",
			ExitCode: exitCode,
		}
	}

	return RunResponse{Output: output, ExitCode: 0, FormattedCode: formattedCode}
}

// ─── Chapter Generation ─────────────────────────────────────────────────────

type GenerateRequest struct {
	Topic      string `json:"topic"`
	Difficulty string `json:"difficulty"`
	Num        int    `json:"num"` // number prefix
}

func generateChapter(book *BookContext, topic, difficulty string, num int) (string, error) {
	slug := fmt.Sprintf("%02d-%s", num, slugify(topic))

	basePrompt := fmt.Sprintf(`Generate a programming chapter in Markdown format for learning %s.

Topic: %s
Difficulty: %s
Language: %s

The chapter MUST follow this EXACT format:

---
title: %s
slug: %s
difficulty: %s
language: %s
---

# %s

## Theory

(Write 2-4 paragraphs explaining the core concepts. Include 1-2 small code examples in %s using fenced code blocks.)

---

## Exercise 1: [Title]

**Difficulty**: Easy

**Description**: [Clear description of what to implement]

**Expected Output**:
`+"```"+`
[exact expected output]
`+"```"+`

**Hints**:
- [Hint 1]
- [Hint 2]

**Starter Code**:
`+"```"+book.Config.Language+`
[starter code template]
`+"```"+`

## Exercise 2: [Title]

(Same format as Exercise 1, Medium difficulty)

## Exercise 3: [Title]

(Same format as Exercise 1, Hard difficulty)

IMPORTANT — Expected Output rules:
- Every exercise MUST include an **Expected Output** section with a fenced code block containing the EXACT, COMPLETE, LITERAL output the program should produce.
- Output must be DETERMINISTIC: no random values, no timestamps, no memory addresses, no UUIDs, no placeholders.
- The expected output is used for automated test verification — it must match the program output exactly (after trimming whitespace).

IMPORTANT — Formatting rules:
- Every fenced code block MUST have both an opening and closing `+"`"+`"`+"`"+`"`+"`"+` line. A missing closing fence will cause a parse failure.
- The **Starter Code** block for the LAST exercise is especially critical — it MUST end with a closing `+"`"+`"`+"`"+`"`+"`"+` on its own line.

IMPORTANT — Descriptions:
- When an exercise involves a visual or spatial concept (e.g., containers, grids, trees, graphs, sliding windows, matrices), include ASCII art in the **Description** to illustrate the problem. This helps learners understand what the algorithm is doing.

Generate exactly 3 exercises with increasing difficulty. Make the exercises practical and interesting.`,
		book.Config.LanguageDisplayName, topic, difficulty, book.Config.Language,
		topic, slug, difficulty, book.Config.Language,
		topic, book.Config.LanguageDisplayName)

	const maxRetries = 3
	systemPrompt := "You are a programming curriculum designer. Generate well-structured educational content. Output ONLY the markdown — no preamble, no commentary, no wrapping code fences."

	var content string
	for attempt := 1; attempt <= maxRetries; attempt++ {
		prompt := basePrompt
		if attempt > 1 {
			log.Printf("[Generate] Retry %d for chapter %q", attempt, topic)
		}

		var err error
		content, err = callClaude(systemPrompt, prompt, 5*time.Minute)
		if err != nil {
			if attempt == maxRetries {
				return "", err
			}
			continue
		}

		content = cleanGeneratedChapter(content)

		// Validate with rich error descriptions
		problems := validateAndDescribeProblems(content)
		if len(problems) > 0 {
			log.Printf("[Generate] Chapter %q has %d problems (attempt %d): %v", topic, len(problems), attempt, problems)

			// Try targeted repair via Claude before expensive full regeneration
			fixed, repairErr := fixChapterWithClaude(content, problems)
			if repairErr == nil {
				fixed = cleanGeneratedChapter(fixed)
				if remainingProblems := validateAndDescribeProblems(fixed); len(remainingProblems) == 0 {
					log.Printf("[Generate] Repair succeeded for chapter %q", topic)
					content = fixed
					break // repair fixed everything
				}
				log.Printf("[Generate] Repair still has problems: %v", validateAndDescribeProblems(fixed))
			} else {
				log.Printf("[Generate] Repair failed: %v", repairErr)
			}

			// Repair didn't work — fall through to full regeneration retry
			if attempt == maxRetries {
				log.Printf("[Generate] Chapter %q still has problems after %d attempts — saving best effort", topic, maxRetries)
				break
			}
			basePrompt = prompt + "\n\n" +
				"CRITICAL — YOUR PREVIOUS OUTPUT HAD THESE PROBLEMS:\n" +
				strings.Join(problems, "\n") + "\n\n" +
				"Please regenerate the ENTIRE chapter, fixing ALL of the above issues. " +
				"Make sure every code block has both opening and closing ``` fences."
			continue
		}

		// Validation passed
		break
	}

	// Try out every exercise before publishing: solve it, run it, and make
	// the Expected Output whatever the code ACTUALLY prints.
	content = verifyExerciseExpectedOutputs(book, slug, content)

	// Save to file
	path := filepath.Join(book.Dir, "data", "chapters", slug+".md")
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		return "", fmt.Errorf("failed to save chapter: %v", err)
	}

	return slug, nil
}

// ─── Exercise Verification by Execution ──────────────────────────────────────
//
// Generated expected outputs are predictions, not facts — the model writes
// them without running anything, so totals and edge cases can be hallucinated
// (e.g. a chapter shipping per-line values that sum to $1999 next to an
// expected total of $2024). The fix: the generator must try out what it
// proposes. For each exercise we have an AI complete the starter code's
// TODOs, execute the result in the book's runner, and rewrite the Expected
// Output block with the output that actually happened.

func verifyExerciseExpectedOutputs(book *BookContext, chapterSlug, content string) string {
	_, exercises := parseExercises(content)
	for _, ex := range exercises {
		if ex.StarterCode == "" || ex.ExpectedOutput == "" {
			continue
		}
		solution, output, err := solveAndRunExercise(book, ex)
		if err != nil {
			log.Printf("[Verify] Exercise %d (%s): could not obtain a working solution: %v — expected output stays unverified", ex.Number, ex.Title, err)
			continue
		}

		// Persist the proven solution as a reference artifact
		solDir := filepath.Join(book.Dir, "data", "solutions", chapterSlug)
		os.MkdirAll(solDir, 0755)
		os.WriteFile(filepath.Join(solDir, fmt.Sprintf("exercise-%d-reference%s", ex.Number, book.Config.FileExtension)), []byte(solution), 0644)

		actual := strings.TrimSpace(output)
		if actual == strings.TrimSpace(ex.ExpectedOutput) {
			log.Printf("[Verify] Exercise %d: expected output confirmed by execution", ex.Number)
			continue
		}
		log.Printf("[Verify] Exercise %d: generated expected output was wrong — replacing with executed output", ex.Number)
		content = replaceExpectedOutput(content, ex.Number, actual)
	}
	return content
}

// solveAndRunExercise completes the exercise's TODOs and executes the result,
// feeding runtime errors back to the model for up to 3 attempts.
func solveAndRunExercise(book *BookContext, ex Exercise) (code, output string, err error) {
	system := "You are an expert programmer. Return ONLY raw code — no markdown fences, no commentary."
	prompt := fmt.Sprintf(`Complete every TODO in this %s exercise's starter code so the program fully satisfies the description. Keep all non-TODO lines exactly as they are.

Exercise description and requirements:
%s

Starter code:
%s

Return the complete runnable program, raw code only.`, book.Config.LanguageDisplayName, ex.Content, ex.StarterCode)

	for attempt := 1; attempt <= 3; attempt++ {
		response, cErr := callCerebras(system, prompt)
		if cErr != nil {
			response, cErr = callClaude(system, prompt, 3*time.Minute)
			if cErr != nil {
				return "", "", cErr
			}
		}
		candidate := stripCodeFences(response)
		run := runCode(book, candidate)
		if run.ExitCode == 0 {
			return candidate, run.Output, nil
		}
		prompt += fmt.Sprintf("\n\nYOUR PREVIOUS ATTEMPT FAILED WITH:\n%s\n\nFix it and return the complete corrected program, raw code only.", run.Output)
	}
	return "", "", fmt.Errorf("no working solution after 3 attempts")
}

// stripCodeFences removes a wrapping ```lang ... ``` fence if present.
func stripCodeFences(s string) string {
	s = strings.TrimSpace(s)
	if !strings.HasPrefix(s, "```") {
		return s
	}
	lines := strings.Split(s, "\n")
	if len(lines) < 2 {
		return s
	}
	lines = lines[1:] // drop opening fence (with optional language tag)
	for i := len(lines) - 1; i >= 0; i-- {
		if strings.TrimSpace(lines[i]) == "```" {
			lines = append(lines[:i], lines[i+1:]...)
			break
		}
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}

// replaceExpectedOutput rewrites the **Expected Output** fenced block of one
// exercise section inside the chapter markdown.
func replaceExpectedOutput(content string, exNum int, actual string) string {
	header := fmt.Sprintf("## Exercise %d:", exNum)
	start := strings.Index(content, header)
	if start == -1 {
		return content
	}
	end := len(content)
	if next := strings.Index(content[start+1:], "\n## Exercise "); next != -1 {
		end = start + 1 + next
	}
	section := content[start:end]

	re := regexp.MustCompile("(?s)(\\*\\*Expected Output\\*\\*:\\s*\\n```[^\\n]*\\n).*?\\n?```")
	loc := re.FindStringSubmatchIndex(section)
	if loc == nil {
		return content
	}
	// Splice manually (ReplaceAllString would mangle $ signs in program output)
	newSection := section[:loc[3]] + actual + "\n```" + section[loc[1]:]
	return content[:start] + newSection + content[end:]
}

// ─── Two-Phase Chapter Generation (V2) ──────────────────────────────────────

// SolutionResult holds the output of phase 1: a verified solution + metadata
type SolutionResult struct {
	Meta           ChapterMeta
	Theory         string
	SolutionCode   string
	ExpectedOutput string
	KeyLines       string // raw key lines text from Claude
}

// parseSolutionResponse extracts the solution, expected output, theory, key lines and meta from Claude's response.
func parseSolutionResponse(content string) (*SolutionResult, error) {
	content = cleanGeneratedChapter(content)

	meta, body := parseFrontmatter(content)
	if meta.Title == "" {
		return nil, fmt.Errorf("missing frontmatter in solution response")
	}

	// Extract theory (everything before ## Solution)
	solIdx := strings.Index(body, "## Solution")
	if solIdx == -1 {
		return nil, fmt.Errorf("missing ## Solution section")
	}
	theory := strings.TrimSpace(body[:solIdx])
	// Remove the leading "# Title" and "---" separator from theory
	if idx := strings.Index(theory, "\n---\n"); idx != -1 {
		// Keep content before the --- separator (which is the # Title + ## Theory)
		theory = strings.TrimSpace(theory[:idx])
	}

	rest := body[solIdx:]

	// Extract expected output
	expectedOutput := ""
	eoIdx := strings.Index(rest, "**Expected Output**")
	if eoIdx == -1 {
		eoIdx = strings.Index(rest, "**Expected output**")
	}
	if eoIdx != -1 {
		eoRest := rest[eoIdx:]
		start := strings.Index(eoRest, "```")
		if start != -1 {
			eoRest = eoRest[start+3:]
			nl := strings.Index(eoRest, "\n")
			if nl != -1 {
				eoRest = eoRest[nl+1:]
				end := strings.Index(eoRest, "```")
				if end != -1 {
					expectedOutput = strings.TrimSpace(eoRest[:end])
				}
			}
		}
	}

	// Extract solution code — find the code block after expected output
	solutionCode := ""
	// Find the code block that contains the actual solution (after expected output block)
	solSection := rest
	if eoIdx != -1 {
		// Skip past the expected output code block
		afterEO := rest[eoIdx:]
		firstFence := strings.Index(afterEO, "```")
		if firstFence != -1 {
			afterFirstFence := afterEO[firstFence+3:]
			nl := strings.Index(afterFirstFence, "\n")
			if nl != -1 {
				afterFirstFence = afterFirstFence[nl+1:]
				closeFence := strings.Index(afterFirstFence, "```")
				if closeFence != -1 {
					// Now find the next code block (the solution code)
					solSection = afterFirstFence[closeFence+3:]
				}
			}
		}
	}

	codeStart := strings.Index(solSection, "```")
	if codeStart != -1 {
		codeRest := solSection[codeStart+3:]
		nl := strings.Index(codeRest, "\n")
		if nl != -1 {
			codeRest = codeRest[nl+1:]
			end := strings.Index(codeRest, "```")
			if end != -1 {
				solutionCode = strings.TrimSpace(codeRest[:end])
			} else {
				solutionCode = strings.TrimSpace(codeRest)
			}
		}
	}

	if solutionCode == "" {
		return nil, fmt.Errorf("could not extract solution code")
	}
	if expectedOutput == "" {
		return nil, fmt.Errorf("could not extract expected output")
	}

	// Extract key lines
	keyLines := ""
	klIdx := strings.Index(body, "## Key Lines")
	if klIdx != -1 {
		keyLines = strings.TrimSpace(body[klIdx+len("## Key Lines"):])
	}

	return &SolutionResult{
		Meta:           meta,
		Theory:         theory,
		SolutionCode:   solutionCode,
		ExpectedOutput: expectedOutput,
		KeyLines:       keyLines,
	}, nil
}

// generateSolution generates and verifies a complete working solution (Phase 1 of V2).
func generateSolution(book *BookContext, topic, difficulty string, num int, sendProgress func(string, int)) (*SolutionResult, error) {
	slug := fmt.Sprintf("%02d-%s", num, slugify(topic))

	prompt := fmt.Sprintf(`Generate a programming chapter with a COMPLETE WORKING SOLUTION for learning %s.

Topic: %s
Difficulty: %s
Language: %s

Output this EXACT format — no preamble, no commentary:

---
title: %s
slug: %s
difficulty: %s
language: %s
---

# %s

## Theory

(Write 2-4 paragraphs explaining the core concepts. Include 1-2 small code examples in %s using fenced code blocks with the language tag.)

---

## Solution

**Expected Output**:
`+"```"+`
(The EXACT, COMPLETE, LITERAL output the program produces. Must be DETERMINISTIC — no random values, no timestamps, no memory addresses.)
`+"```"+`

`+"```"+book.Config.Language+`
(A complete working program that compiles and produces the expected output above. This is the REFERENCE SOLUTION that students will work toward.)
`+"```"+`

## Key Lines

Identify the lines from the solution code that are critical for teaching the concept.
Order them from EASIEST to HARDEST to implement independently.
Group them into exactly 5 difficulty tiers. Use the ACTUAL LINE NUMBERS from the solution code above.

Format EXACTLY like this (use actual line numbers):
- Tier 1 (1 line, easiest): Line 15 - brief description
- Tier 2 (2-3 lines): Lines 20-21 - brief description
- Tier 3 (4-6 lines): Lines 23-26 - brief description
- Tier 4 (7-10 lines): Lines 15, 20-21, 23-26 - brief description
- Tier 5 (all key lines): Lines 15, 20-21, 23-26, 28-30 - full algorithm

IMPORTANT:
- The solution MUST be a single complete program with a main() function
- The solution MUST compile and run without errors
- The expected output MUST exactly match what the program produces
- Do NOT include any text after the Key Lines section
- Each tier includes ALL lines from previous tiers plus new ones
- Tier 5 must list ALL key lines combined`,
		book.Config.LanguageDisplayName, topic, difficulty, book.Config.Language,
		topic, slug, difficulty, book.Config.Language,
		topic, book.Config.LanguageDisplayName)

	systemPrompt := "You are a programming curriculum designer. Generate well-structured educational content with a verified working solution. Output ONLY the markdown — no preamble, no commentary, no wrapping code fences."

	const maxRetries = 3
	for attempt := 1; attempt <= maxRetries; attempt++ {
		if attempt > 1 {
			sendProgress(fmt.Sprintf("Retrying solution generation (attempt %d)...", attempt), 15)
		}

		response, err := callClaude(systemPrompt, prompt, 5*time.Minute)
		if err != nil {
			if attempt == maxRetries {
				return nil, fmt.Errorf("failed to generate solution: %v", err)
			}
			continue
		}

		result, err := parseSolutionResponse(response)
		if err != nil {
			log.Printf("[GenerateV2] Parse error (attempt %d): %v", attempt, err)
			if attempt == maxRetries {
				return nil, fmt.Errorf("failed to parse solution: %v", err)
			}
			continue
		}
		result.Meta.Slug = slug

		// Verify the solution compiles and produces expected output
		sendProgress("Verifying solution compiles...", 30)
		runResult := runCode(book, result.SolutionCode)

		if runResult.ExitCode != 0 {
			log.Printf("[GenerateV2] Solution failed to compile/run (attempt %d): %s", attempt, runResult.Output)
			if attempt == maxRetries {
				return nil, fmt.Errorf("solution does not compile: %s", runResult.Output)
			}
			// Add error feedback to prompt for retry
			prompt += fmt.Sprintf("\n\nCRITICAL — YOUR PREVIOUS SOLUTION HAD THIS ERROR:\n%s\n\nFix the solution so it compiles and runs correctly.", runResult.Output)
			continue
		}

		// Check output matches
		actualOutput := strings.TrimSpace(runResult.Output)
		expectedOutput := strings.TrimSpace(result.ExpectedOutput)
		if actualOutput != expectedOutput {
			log.Printf("[GenerateV2] Output mismatch (attempt %d):\nExpected: %q\nActual: %q", attempt, expectedOutput, actualOutput)
			if attempt == maxRetries {
				// Use actual output as expected output since the code runs
				log.Printf("[GenerateV2] Using actual output as expected output on final attempt")
				result.ExpectedOutput = actualOutput
			} else {
				prompt += fmt.Sprintf("\n\nCRITICAL — YOUR SOLUTION'S OUTPUT DID NOT MATCH:\nExpected: %s\nActual: %s\n\nFix either the code or the expected output so they match exactly.", expectedOutput, actualOutput)
				continue
			}
		}

		// Use formatted code if available
		if runResult.FormattedCode != "" {
			result.SolutionCode = runResult.FormattedCode
		}

		sendProgress("Solution verified!", 40)
		log.Printf("[GenerateV2] Solution verified for %q (attempt %d)", topic, attempt)
		return result, nil
	}

	return nil, fmt.Errorf("failed to generate valid solution after %d attempts", maxRetries)
}

// generateSingleExercise generates one exercise from a verified solution.
func generateSingleExercise(book *BookContext, num int, sol *SolutionResult, tierLines string, difficulty string) (*Exercise, string, error) {
	prompt := fmt.Sprintf(`You are creating exercise %d of 5 for a programming chapter about "%s".

Here is the COMPLETE WORKING SOLUTION:
`+"```"+book.Config.Language+`
%s
`+"```"+`

Expected output (MUST be identical for all exercises):
`+"```"+`
%s
`+"```"+`

For exercise %d, the student must implement these lines (remove them and replace with TODO comments):
%s

Generate ONLY this exercise in this EXACT format — nothing else:

## Exercise %d: [Creative Title Related to the Concept]

**Difficulty**: %s

**Description**: [1-2 paragraphs describing what the student needs to implement. If the concept is visual/spatial, include ASCII art. Reference the specific TODO lines they need to fill in.]

**Expected Output**:
`+"```"+`
%s
`+"```"+`

**Hints**:
- [Hint 1 — specific to the lines being implemented]
- [Hint 2 — a Go syntax or concept hint]
- [Hint 3 — optional, for harder exercises]

**Starter Code**:
`+"```"+book.Config.Language+`
[The EXACT solution code above, but with ONLY the specified lines replaced by // TODO comments. Keep ALL other lines exactly as they are.]
`+"```"+`

CRITICAL RULES:
- The starter code MUST be the exact solution with ONLY the specified lines replaced by // TODO: comments
- Do NOT change any other lines — not imports, not print statements, not variable declarations that aren't in the specified lines
- Each // TODO comment should briefly describe what needs to be implemented on that line
- When the student fills in the TODOs correctly, the program MUST produce the exact expected output
- Every code block MUST have both opening and closing `+"`"+`"`+"`"+`"`+"`"+` fences`,
		num, sol.Meta.Title,
		sol.SolutionCode,
		sol.ExpectedOutput,
		num,
		tierLines,
		num,
		difficulty,
		sol.ExpectedOutput)

	systemPrompt := "You are a programming exercise designer. Generate a single exercise from a verified solution by replacing specific lines with TODO comments. Output ONLY the exercise markdown — no preamble, no commentary."

	response, err := callClaude(systemPrompt, prompt, 3*time.Minute)
	if err != nil {
		return nil, "", fmt.Errorf("failed to generate exercise %d: %v", num, err)
	}

	// Clean and parse the exercise
	response = cleanGeneratedChapter(response)

	// Ensure the response has the exercise header
	if !strings.Contains(response, fmt.Sprintf("## Exercise %d:", num)) {
		response = fmt.Sprintf("## Exercise %d: Exercise\n\n%s", num, response)
	}

	_, exercises := parseExercises(response)

	// Check if parsing succeeded and exercise is complete
	needsRepair := len(exercises) == 0
	if !needsRepair && (exercises[0].StarterCode == "" || exercises[0].ExpectedOutput == "") {
		needsRepair = true
	}

	if needsRepair {
		// Build problem descriptions for repair
		var problems []string
		if len(exercises) == 0 {
			problems = append(problems, "- Could not parse any exercise from the output. Must have '## Exercise N: Title' header.")
		} else {
			if exercises[0].StarterCode == "" {
				problems = append(problems, "- The **Starter Code** section is missing or has malformed code fences (needs opening ```go and closing ```).")
			}
			if exercises[0].ExpectedOutput == "" {
				problems = append(problems, "- The **Expected Output** section is missing or has malformed code fences (needs opening ``` and closing ```).")
			}
		}

		log.Printf("[Exercise %d] Attempting repair for %d problems", num, len(problems))
		fixed, repairErr := fixChapterWithClaude(response, problems)
		if repairErr == nil {
			fixed = cleanGeneratedChapter(fixed)
			if !strings.Contains(fixed, fmt.Sprintf("## Exercise %d:", num)) {
				fixed = fmt.Sprintf("## Exercise %d: Exercise\n\n%s", num, fixed)
			}
			_, repaired := parseExercises(fixed)
			if len(repaired) > 0 && repaired[0].StarterCode != "" && repaired[0].ExpectedOutput != "" {
				log.Printf("[Exercise %d] Repair succeeded", num)
				exercises = repaired
				response = fixed
			} else {
				log.Printf("[Exercise %d] Repair did not fix all problems", num)
			}
		} else {
			log.Printf("[Exercise %d] Repair failed: %v", num, repairErr)
		}
	}

	if len(exercises) == 0 {
		return nil, "", fmt.Errorf("failed to parse exercise %d from response (even after repair attempt)", num)
	}

	ex := exercises[0]
	ex.Number = num
	return &ex, response, nil
}

// generateChapterV2 implements the two-phase solution-first approach.
// It returns the slug and sends progress events via the callback.
// The exerciseCh channel receives exercises as they're generated.
func generateChapterV2(book *BookContext, topic, difficulty string, num int, sendProgress func(string, int), theoryCh chan<- *SolutionResult, exerciseCh chan<- Exercise) (string, *SolutionResult, error) {
	// Phase 1: Generate and verify the solution
	sendProgress("Generating solution...", 10)
	sol, err := generateSolution(book, topic, difficulty, num, sendProgress)
	if err != nil {
		return "", nil, err
	}

	// Save reference solution
	solDir := filepath.Join(book.Dir, "data", "solutions", sol.Meta.Slug)
	os.MkdirAll(solDir, 0755)
	os.WriteFile(filepath.Join(solDir, "reference"+book.Config.FileExtension), []byte(sol.SolutionCode), 0644)

	// Notify that theory/meta is ready
	theoryCh <- sol

	// Phase 2: Generate 5 exercises in parallel
	sendProgress("Creating exercises...", 50)

	// Parse key lines into tiers
	tiers := parseKeyLineTiers(sol.KeyLines)
	difficulties := []string{"Easy", "Easy", "Medium", "Medium", "Hard"}

	type exerciseResult struct {
		num      int
		exercise *Exercise
		rawMD    string
		err      error
	}

	resultCh := make(chan exerciseResult, 5)
	for i := 0; i < 5; i++ {
		tierDesc := "all key lines"
		if i < len(tiers) {
			tierDesc = tiers[i]
		}
		diff := difficulties[i]
		exNum := i + 1
		go func(n int, tier, d string) {
			ex, rawMD, err := generateSingleExercise(book, n, sol, tier, d)
			resultCh <- exerciseResult{n, ex, rawMD, err}
		}(exNum, tierDesc, diff)
	}

	// Collect results, send to channel as they arrive
	exercises := make([]*Exercise, 5)
	rawMDs := make([]string, 5)
	var genErrors []string

	for i := 0; i < 5; i++ {
		result := <-resultCh
		if result.err != nil {
			log.Printf("[GenerateV2] Exercise %d failed: %v", result.num, result.err)
			genErrors = append(genErrors, result.err.Error())
			continue
		}
		exercises[result.num-1] = result.exercise
		rawMDs[result.num-1] = result.rawMD
		progress := 50 + (result.num * 10)
		if progress > 95 {
			progress = 95
		}
		sendProgress(fmt.Sprintf("Exercise %d ready", result.num), progress)
		exerciseCh <- *result.exercise
	}

	// Assemble the chapter markdown
	var sb strings.Builder
	fmt.Fprintf(&sb, "---\ntitle: %s\nslug: %s\ndifficulty: %s\nlanguage: %s\n---\n\n",
		sol.Meta.Title, sol.Meta.Slug, sol.Meta.Difficulty, sol.Meta.Language)
	sb.WriteString(sol.Theory)
	sb.WriteString("\n\n---\n\n")

	for i, rawMD := range rawMDs {
		if rawMD != "" {
			sb.WriteString(rawMD)
			sb.WriteString("\n\n")
		} else if exercises[i] != nil {
			// Fallback: construct from exercise struct
			sb.WriteString(fmt.Sprintf("## Exercise %d: %s\n\n", exercises[i].Number, exercises[i].Title))
			sb.WriteString(exercises[i].Content)
			sb.WriteString("\n\n")
		}
	}

	chapterContent := sb.String()

	// Save chapter file
	path := filepath.Join(book.Dir, "data", "chapters", sol.Meta.Slug+".md")
	if err := os.WriteFile(path, []byte(chapterContent), 0644); err != nil {
		return "", nil, fmt.Errorf("failed to save chapter: %v", err)
	}

	if len(genErrors) > 0 {
		log.Printf("[GenerateV2] %d exercise(s) failed to generate: %v", len(genErrors), genErrors)
	}

	return sol.Meta.Slug, sol, nil
}

// parseKeyLineTiers extracts tier descriptions from the Key Lines section.
func parseKeyLineTiers(keyLines string) []string {
	tiers := make([]string, 5)
	lines := strings.Split(keyLines, "\n")

	tierIdx := 0
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "- Tier") || strings.HasPrefix(line, "* Tier") {
			// Extract the description after the colon
			colonIdx := strings.Index(line, ":")
			if colonIdx != -1 && tierIdx < 5 {
				tiers[tierIdx] = strings.TrimSpace(line[colonIdx+1:])
				tierIdx++
			}
		} else if strings.HasPrefix(line, "-") || strings.HasPrefix(line, "*") {
			// Generic bullet — might be a tier description without the Tier prefix
			if tierIdx < 5 {
				tiers[tierIdx] = strings.TrimSpace(strings.TrimLeft(line, "-* "))
				tierIdx++
			}
		}
	}

	// Fill any empty tiers with cumulative descriptions
	for i := range tiers {
		if tiers[i] == "" {
			tiers[i] = fmt.Sprintf("Lines from tiers 1-%d combined", i+1)
		}
	}

	return tiers
}

// validateChapter checks that a generated chapter has all required sections
// and returns a list of problems found (empty = valid).
func validateChapter(content string) []string {
	var problems []string

	// Check frontmatter
	meta, body := parseFrontmatter(content)
	if meta.Title == "" {
		problems = append(problems, "- Missing or invalid frontmatter (must start with --- and include title/slug/difficulty/language)")
	}

	// Parse exercises
	_, exercises := parseExercises(body)
	if len(exercises) == 0 {
		problems = append(problems, "- No exercises found (need ## Exercise N: Title headers)")
		return problems
	}

	if len(exercises) < 3 {
		problems = append(problems, fmt.Sprintf("- Only %d exercise(s) found, need at least 3", len(exercises)))
	}

	for _, ex := range exercises {
		prefix := fmt.Sprintf("- Exercise %d (%s)", ex.Number, ex.Title)
		if ex.StarterCode == "" {
			problems = append(problems, prefix+": missing or malformed **Starter Code** section (needs opening and closing ``` fences)")
		}
		if ex.ExpectedOutput == "" {
			problems = append(problems, prefix+": missing or malformed **Expected Output** section (needs opening and closing ``` fences)")
		}
	}

	return problems
}

// validateAndDescribeProblems performs rich validation and returns Claude-friendly
// error descriptions that can be sent back to Claude for targeted repair.
func validateAndDescribeProblems(content string) []string {
	var problems []string

	// Check for markdown wrapper (```markdown ... ```)
	lines := strings.Split(content, "\n")
	for _, line := range lines[:min(5, len(lines))] {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") && trimmed != "```" && !strings.HasPrefix(trimmed, "```\n") {
			// Found something like ```markdown or ```yaml before frontmatter
			if !strings.Contains(trimmed[3:], "go") && !strings.Contains(trimmed[3:], "python") {
				problems = append(problems, "- The output is wrapped in a markdown code fence (e.g. ```markdown). Do NOT wrap the output in any code fence — output raw markdown directly.")
				break
			}
		}
		if trimmed == "---" {
			break // reached frontmatter, no wrapper
		}
	}

	// Check frontmatter
	meta, body := parseFrontmatter(content)
	if meta.Title == "" {
		problems = append(problems, "- Missing or empty 'title' in frontmatter. The file must start with ---\\ntitle: <title>\\nslug: <slug>\\ndifficulty: <difficulty>\\nlanguage: <language>\\n---")
	}
	if meta.Slug == "" {
		problems = append(problems, "- Missing or empty 'slug' in frontmatter")
	}
	if meta.Difficulty == "" {
		problems = append(problems, "- Missing or empty 'difficulty' in frontmatter")
	}
	if meta.Language == "" {
		problems = append(problems, "- Missing or empty 'language' in frontmatter")
	}

	// Check for empty frontmatter block (---\n\n--- pattern)
	dashIdx := strings.Index(content, "---")
	if dashIdx >= 0 {
		rest := content[dashIdx+3:]
		nextDash := strings.Index(rest, "\n---")
		if nextDash >= 0 {
			between := strings.TrimSpace(rest[:nextDash])
			if between == "" || (strings.Contains(between, "```") && !strings.Contains(between, "title:")) {
				problems = append(problems, "- The frontmatter block between --- delimiters is empty or contains a code fence instead of YAML metadata. The frontmatter must contain title/slug/difficulty/language fields directly.")
			}
		}
	}

	// Parse exercises
	_, exercises := parseExercises(body)
	if len(exercises) == 0 {
		problems = append(problems, "- No exercises found. Each exercise must start with a '## Exercise N: Title' header.")
		return problems
	}

	if len(exercises) < 3 {
		problems = append(problems, fmt.Sprintf("- Only %d exercise(s) found, need at least 3. Each exercise must start with '## Exercise N: Title'.", len(exercises)))
	}

	// Check code fence balance across entire content
	fenceCount := 0
	for _, line := range lines {
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			fenceCount++
		}
	}
	if fenceCount%2 != 0 {
		problems = append(problems, fmt.Sprintf("- Unbalanced code fences: found %d ``` markers (odd number). Every opening ``` must have a matching closing ```. Check that no code block is missing its closing fence.", fenceCount))
	}

	// Per-exercise validation
	for _, ex := range exercises {
		prefix := fmt.Sprintf("- Exercise %d (%s)", ex.Number, ex.Title)
		if ex.StarterCode == "" {
			problems = append(problems, prefix+": the **Starter Code** section is missing or has malformed code fences. It must contain a fenced code block with both opening (```go) and closing (```) markers.")
		}
		if ex.ExpectedOutput == "" {
			problems = append(problems, prefix+": the **Expected Output** section is missing or has malformed code fences. It must contain a fenced code block with both opening (```) and closing (```) markers.")
		}
		if !strings.Contains(ex.Content, "**Difficulty**") {
			problems = append(problems, prefix+": missing **Difficulty** section. Each exercise must have a **Difficulty**: Easy/Medium/Hard line.")
		}
		if !strings.Contains(ex.Content, "**Description**") {
			problems = append(problems, prefix+": missing **Description** section. Each exercise must have a **Description**: paragraph describing what to implement.")
		}
		if !strings.Contains(ex.Content, "**Hints**") {
			problems = append(problems, prefix+": missing **Hints** section. Each exercise must have a **Hints**: section with bullet points.")
		}
	}

	return problems
}

// fixChapterWithClaude sends the malformed output and specific parsing errors back to
// Claude for targeted repair. This is faster than regenerating from scratch.
func fixChapterWithClaude(original string, problems []string) (string, error) {
	systemPrompt := "You are a markdown formatting repair tool. Fix ONLY the listed problems in the given markdown. Do NOT change any content, exercises, code logic, or text. Output ONLY the corrected raw markdown — no preamble, no wrapping code fence, no commentary."

	prompt := fmt.Sprintf(`Your previous output had these parsing errors:

%s

Here is the original output that needs fixing:

%s

Please output the FIXED version. Rules:
- Fix ONLY the listed problems — do not change content, exercises, or code logic
- Ensure the file starts with --- followed by YAML frontmatter (title, slug, difficulty, language) and ends with ---
- Ensure all code blocks have matching opening and closing `+"`"+`"`+"`"+`"`+"`"+` fences
- Ensure every exercise has **Starter Code** and **Expected Output** sections with properly fenced code blocks
- Output ONLY the corrected markdown — no preamble, no wrapping code fence, no explanation`,
		strings.Join(problems, "\n"),
		original)

	log.Printf("[RepairChapter] Sending %d problems to Claude for repair", len(problems))
	fixed, err := callClaude(systemPrompt, prompt, 90*time.Second)
	if err != nil {
		return "", fmt.Errorf("repair call failed: %v", err)
	}

	log.Printf("[RepairChapter] Got repair response (%d bytes)", len(fixed))
	return fixed, nil
}

func cleanGeneratedChapter(content string) string {
	content = strings.TrimSpace(content)

	// Strip preamble text before the first "---"
	idx := strings.Index(content, "---")
	if idx > 0 {
		content = content[idx:]
	}

	// Remove outer markdown code fence if content starts with ```markdown or similar
	if strings.HasPrefix(content, "```") {
		nlIdx := strings.Index(content, "\n")
		if nlIdx != -1 {
			content = strings.TrimSpace(content[nlIdx+1:])
		}
	}

	// Handle pattern: ---\n(empty/junk)\n```markdown\n---\ntitle: ...\n---
	// Claude sometimes wraps real frontmatter inside an empty frontmatter block + code fence
	if strings.HasPrefix(content, "---") {
		rest := content[3:]
		nextDash := strings.Index(rest, "\n---")
		if nextDash >= 0 {
			between := strings.TrimSpace(rest[:nextDash])
			if strings.Contains(between, "```") && !strings.Contains(between, "title:") {
				afterSecondDash := rest[nextDash+4:]
				content = strings.TrimSpace(afterSecondDash)
				if !strings.HasPrefix(content, "---") {
					content = "---\n" + content
				}
				log.Printf("[CleanChapter] Stripped empty frontmatter wrapper with code fence")
			}
		}
	}

	// Strip trailing conversational lines ("Would you like me to...", etc.)
	lines := strings.Split(content, "\n")
	lastContentLine := len(lines) - 1
	for lastContentLine >= 0 {
		trimmed := strings.TrimSpace(lines[lastContentLine])
		if trimmed == "" ||
			strings.HasPrefix(trimmed, "Would you") ||
			strings.HasPrefix(trimmed, "Let me know") ||
			strings.HasPrefix(trimmed, "I hope") ||
			strings.HasPrefix(trimmed, "Feel free") ||
			strings.HasPrefix(trimmed, "All expected outputs") {
			lastContentLine--
		} else {
			break
		}
	}

	// Strip trailing bare closing fence if it's an outer wrapper (``` on the very last non-empty line)
	if lastContentLine >= 0 {
		trimmed := strings.TrimSpace(lines[lastContentLine])
		if trimmed == "```" || trimmed == "````" {
			// Check if this looks like an outer wrapper (not part of an exercise code block)
			// by seeing if the line before is also empty or conversational
			if lastContentLine > 0 {
				prevTrimmed := strings.TrimSpace(lines[lastContentLine-1])
				if prevTrimmed == "" || strings.HasPrefix(prevTrimmed, "Would you") || strings.HasPrefix(prevTrimmed, "Let me know") {
					lastContentLine--
				}
			}
		}
	}

	content = strings.Join(lines[:lastContentLine+1], "\n")
	return strings.TrimSpace(content)
}

func slugify(s string) string {
	s = strings.ToLower(s)
	s = strings.ReplaceAll(s, " ", "-")
	reg := regexp.MustCompile(`[^a-z0-9-]`)
	s = reg.ReplaceAllString(s, "")
	s = regexp.MustCompile(`-+`).ReplaceAllString(s, "-")
	return strings.Trim(s, "-")
}

// ─── Analysis Helpers ────────────────────────────────────────────────────────

func getRecentErrors(book *BookContext, chapter, exercise string, limit int) string {
	rows, err := book.DB.Query(
		`SELECT error_output, error_type, analysis FROM error_history
		 WHERE chapter = ? AND exercise = ? ORDER BY created_at DESC LIMIT ?`,
		chapter, exercise, limit,
	)
	if err != nil {
		return "[]"
	}
	defer rows.Close()

	var errors []map[string]string
	for rows.Next() {
		var output, errType, analysis string
		rows.Scan(&output, &errType, &analysis)
		errors = append(errors, map[string]string{
			"error": output, "type": errType, "analysis": analysis,
		})
	}
	if errors == nil {
		return "[]"
	}
	data, _ := json.Marshal(errors)
	return string(data)
}

func getAllSkillsJSON(book *BookContext) string {
	rows, err := book.DB.Query(`SELECT topic, score, confidence FROM skills ORDER BY score DESC`)
	if err != nil {
		return "[]"
	}
	defer rows.Close()

	var skills []map[string]interface{}
	for rows.Next() {
		var topic string
		var score, confidence float64
		rows.Scan(&topic, &score, &confidence)
		skills = append(skills, map[string]interface{}{
			"topic": topic, "score": score, "confidence": confidence,
		})
	}
	if skills == nil {
		return "[]"
	}
	data, _ := json.Marshal(skills)
	return string(data)
}

func getRecentInsightsJSON(book *BookContext, limit int) string {
	rows, err := book.DB.Query(
		`SELECT chapter, exercise, trigger_type, observation, misconception, strength
		 FROM insights ORDER BY created_at DESC LIMIT ?`, limit,
	)
	if err != nil {
		return "[]"
	}
	defer rows.Close()

	var insights []map[string]string
	for rows.Next() {
		var ch, ex, trigger, obs, misc, str string
		rows.Scan(&ch, &ex, &trigger, &obs, &misc, &str)
		insights = append(insights, map[string]string{
			"chapter": ch, "exercise": ex, "trigger": trigger,
			"observation": obs, "misconception": misc, "strength": str,
		})
	}
	if insights == nil {
		return "[]"
	}
	data, _ := json.Marshal(insights)
	return string(data)
}

func getPendingTodosJSON(book *BookContext) string {
	rows, err := book.DB.Query(
		`SELECT id, topic, description, priority FROM learning_todos
		 WHERE status = 'pending' ORDER BY priority DESC`)
	if err != nil {
		return "[]"
	}
	defer rows.Close()

	var todos []map[string]interface{}
	for rows.Next() {
		var id, priority int
		var topic, desc string
		rows.Scan(&id, &topic, &desc, &priority)
		todos = append(todos, map[string]interface{}{
			"id": id, "topic": topic, "description": desc, "priority": priority,
		})
	}
	if todos == nil {
		return "[]"
	}
	data, _ := json.Marshal(todos)
	return string(data)
}

// ─── Analysis Worker ────────────────────────────────────────────────────────

func queueAnalysis(book *BookContext, chapter, exercise, code, output, triggerType string) {
	var count int
	err := book.DB.QueryRow(
		`SELECT COUNT(*) FROM analysis_queue
		 WHERE chapter = ? AND exercise = ? AND status IN ('pending', 'processing')`,
		chapter, exercise,
	).Scan(&count)
	if err == nil && count > 0 {
		log.Printf("Analysis debounced for %s/%s", chapter, exercise)
		return
	}

	_, err = book.DB.Exec(
		`INSERT INTO analysis_queue (chapter, exercise, code, output, trigger_type) VALUES (?, ?, ?, ?, ?)`,
		chapter, exercise, code, output, triggerType,
	)
	if err != nil {
		log.Printf("Failed to queue analysis: %v", err)
	}
}

func startAnalysisWorker() {
	go func() {
		for {
			time.Sleep(2 * time.Second)
			bookRegistryMu.RLock()
			books := make([]*BookContext, 0, len(bookRegistry))
			for _, b := range bookRegistry {
				books = append(books, b)
			}
			bookRegistryMu.RUnlock()
			for _, book := range books {
				processNextAnalysis(book)
			}
		}
	}()
	log.Println("Analysis worker started")
}

func processNextAnalysis(book *BookContext) {
	var id int
	var chapter, exercise, code, output, triggerType string
	err := book.DB.QueryRow(
		`SELECT id, chapter, exercise, code, output, trigger_type
		 FROM analysis_queue WHERE status = 'pending' ORDER BY created_at ASC LIMIT 1`,
	).Scan(&id, &chapter, &exercise, &code, &output, &triggerType)
	if err != nil {
		return
	}

	book.DB.Exec(`UPDATE analysis_queue SET status = 'processing', processed_at = datetime('now') WHERE id = ?`, id)

	log.Printf("Processing analysis job %d: %s/%s (%s)", id, chapter, exercise, triggerType)

	analysisResult, err := runAnalysis(book, chapter, exercise, code, output, triggerType)
	if err != nil {
		log.Printf("Analysis failed for job %d: %v", id, err)
		book.DB.Exec(`UPDATE analysis_queue SET status = 'failed' WHERE id = ?`, id)
		return
	}

	// Check if job was cancelled while Claude was thinking (user ran again)
	var currentStatus string
	book.DB.QueryRow(`SELECT status FROM analysis_queue WHERE id = ?`, id).Scan(&currentStatus)
	if currentStatus == "cancelled" {
		log.Printf("Analysis job %d was superseded, discarding results", id)
		return
	}

	storeAnalysisResults(book, chapter, exercise, code, output, triggerType, analysisResult)
	book.DB.Exec(`UPDATE analysis_queue SET status = 'done' WHERE id = ?`, id)
	log.Printf("Analysis complete for job %d", id)
}

func getExpectedOutput(book *BookContext, chapter, exercise string) string {
	ch, err := loadChapter(book, chapter)
	if err != nil {
		return "(not available)"
	}
	// exercise key is like "exercise-1" → extract number
	numStr := strings.TrimPrefix(exercise, "exercise-")
	num := 0
	fmt.Sscanf(numStr, "%d", &num)
	for _, ex := range ch.Exercises {
		if ex.Number == num {
			if ex.ExpectedOutput != "" {
				return ex.ExpectedOutput
			}
			return "(not defined)"
		}
	}
	return "(not available)"
}

func getExerciseContext(book *BookContext, chapter, exercise string) string {
	ch, err := loadChapter(book, chapter)
	if err != nil {
		return ""
	}
	numStr := strings.TrimPrefix(exercise, "exercise-")
	num := 0
	fmt.Sscanf(numStr, "%d", &num)
	for _, ex := range ch.Exercises {
		if ex.Number == num {
			// Extract description from content (everything before **Expected Output** or **Hints**)
			content := ex.Content
			for _, marker := range []string{"**Expected Output**", "**Expected output**", "**Hints**", "**Starter Code**", "**Starter code**"} {
				if idx := strings.Index(content, marker); idx != -1 {
					content = content[:idx]
				}
			}
			return fmt.Sprintf("Exercise %d: %s\n%s", ex.Number, ex.Title, strings.TrimSpace(content))
		}
	}
	return ""
}

func runAnalysis(book *BookContext, chapter, exercise, code, output, triggerType string) (*AnalysisResult, error) {
	var prompt string
	if triggerType == "run" {
		expectedOutput := getExpectedOutput(book, chapter, exercise)
		exerciseContext := getExerciseContext(book, chapter, exercise)
		prompt = fmt.Sprintf(analysisRunPrompt,
			book.Config.LanguageDisplayName,
			chapter, exercise,
			exerciseContext,
			addLineNumbers(code), output,
			expectedOutput,
			getRecentErrors(book, chapter, exercise, 3),
			getAllSkillsJSON(book),
		)
	} else {
		prompt = fmt.Sprintf(analysisCompletePrompt,
			book.Config.LanguageDisplayName,
			chapter, exercise, code,
			getAllSkillsJSON(book),
			getRecentInsightsJSON(book, 5),
			getPendingTodosJSON(book),
		)
	}

	// Cerebras first (near-instant), claude haiku as fallback
	const analysisSystem = "You are a learning analytics engine. Return only valid JSON."
	response, err := callCerebras(analysisSystem, prompt)
	if err != nil {
		log.Printf("Cerebras analysis failed (%v), falling back to claude haiku", err)
		response, err = callClaudeModel("haiku", analysisSystem, prompt)
	}
	if err != nil {
		return nil, err
	}

	response = strings.TrimSpace(response)
	if strings.HasPrefix(response, "```") {
		lines := strings.SplitN(response, "\n", 2)
		if len(lines) > 1 {
			response = lines[1]
		}
		if idx := strings.LastIndex(response, "```"); idx != -1 {
			response = response[:idx]
		}
		response = strings.TrimSpace(response)
	}

	var result AnalysisResult
	if err := json.Unmarshal([]byte(response), &result); err != nil {
		return nil, fmt.Errorf("failed to parse analysis JSON: %v\nResponse: %s", err, response)
	}

	return &result, nil
}

func storeAnalysisResults(book *BookContext, chapter, exercise, code, output, triggerType string, result *AnalysisResult) {
	book.DB.Exec(
		`INSERT INTO insights (chapter, exercise, trigger_type, observation, misconception, strength, verdict, verdict_reason, proposed_fix)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		chapter, exercise, triggerType, result.Observation, result.Misconception, result.Strength,
		result.Verdict, result.VerdictReason, result.ProposedFix,
	)

	if result.ErrorType != "" && result.ErrorType != "none" {
		book.DB.Exec(
			`INSERT INTO error_history (chapter, exercise, code, error_output, error_type, analysis)
			 VALUES (?, ?, ?, ?, ?, ?)`,
			chapter, exercise, code, output, result.ErrorType, result.ErrorAnalysis,
		)
	}

	for _, su := range result.SkillUpdates {
		if triggerType == "run" {
			book.DB.Exec(
				`INSERT INTO skills (topic, score, confidence) VALUES (?, MAX(0, MIN(10, 5 + ?)), 0.3)
				 ON CONFLICT(topic) DO UPDATE SET
				 score = MAX(0, MIN(10, score + ?)),
				 confidence = MIN(1, confidence + 0.1),
				 updated_at = datetime('now')`,
				su.Topic, su.Delta, su.Delta,
			)
		} else {
			book.DB.Exec(
				`INSERT INTO skills (topic, score, confidence) VALUES (?, ?, 0.8)
				 ON CONFLICT(topic) DO UPDATE SET
				 score = ?,
				 confidence = MAX(confidence, 0.8),
				 updated_at = datetime('now')`,
				su.Topic, su.Score, su.Score,
			)
		}
		// Record skill history for growth charts
		var currentScore float64
		book.DB.QueryRow(`SELECT score FROM skills WHERE topic = ?`, su.Topic).Scan(&currentScore)
		book.DB.Exec(`INSERT INTO skill_history (topic, score) VALUES (?, ?)`, su.Topic, currentScore)
	}

	for _, todo := range result.Todos {
		if todo.Description != "" {
			book.DB.Exec(
				`INSERT INTO learning_todos (topic, description, priority) VALUES (?, ?, ?)`,
				todo.Topic, todo.Description, todo.Priority,
			)
		}
	}

	for _, cs := range result.ChapterSuggs {
		if cs.Topic != "" {
			book.DB.Exec(
				`INSERT INTO chapter_suggestions (topic, reason, difficulty) VALUES (?, ?, ?)`,
				cs.Topic, cs.Reason, cs.Difficulty,
			)
		}
	}

	// Store annotations (hard cap at 2)
	if len(result.Annotations) > 0 {
		// Clear old annotations for this exercise
		book.DB.Exec(`DELETE FROM annotations WHERE chapter = ? AND exercise = ? AND source = 'analysis'`, chapter, exercise)

		totalLines := len(strings.Split(code, "\n"))
		stored := 0
		for _, ann := range result.Annotations {
			if stored >= 2 {
				break
			}
			// Validate line number
			if ann.Line < 1 || ann.Line > totalLines {
				continue
			}
			// Clamp level to 1-7 range
			level := ann.Level
			if level < 1 {
				level = 1
			}
			if level > 7 {
				level = 7
			}
			if ann.Message == "" {
				continue
			}
			book.DB.Exec(
				`INSERT INTO annotations (chapter, exercise, line, level, type, message, source) VALUES (?, ?, ?, ?, ?, ?, 'analysis')`,
				chapter, exercise, ann.Line, level, ann.Type, ann.Message,
			)
			stored++
		}
	}
}

// ─── Annotation Handler ─────────────────────────────────────────────────────

type AnnotationsResponse struct {
	Annotations   []AnnotationItem `json:"annotations"`
	Observation   string           `json:"observation,omitempty"`
	Misconception string           `json:"misconception,omitempty"`
	Strength      string           `json:"strength,omitempty"`
	ErrorType     string           `json:"errorType,omitempty"`
	ErrorAnalysis string           `json:"errorAnalysis,omitempty"`
	Verdict       *int             `json:"verdict"`
	VerdictReason string           `json:"verdictReason,omitempty"`
	ProposedFix   string           `json:"proposedFix,omitempty"`
	Pending       bool             `json:"pending"`
}

func handleGetAnnotations(w http.ResponseWriter, r *http.Request) {
	book, err := getBook(r)
	if err != nil {
		jsonError(w, err.Error(), http.StatusNotFound)
		return
	}
	chapter := r.PathValue("chapter")
	exercise := r.PathValue("exercise")

	rows, err := book.DB.Query(
		`SELECT line, level, type, message FROM annotations
		 WHERE chapter = ? AND exercise = ?
		 ORDER BY line ASC`, chapter, exercise,
	)
	if err != nil {
		jsonError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var annotations []AnnotationItem
	for rows.Next() {
		var a AnnotationItem
		rows.Scan(&a.Line, &a.Level, &a.Type, &a.Message)
		annotations = append(annotations, a)
	}
	if annotations == nil {
		annotations = []AnnotationItem{}
	}

	// Check if there's a pending/processing analysis job
	resp := AnnotationsResponse{Annotations: annotations}
	var pendingCount int
	book.DB.QueryRow(
		`SELECT COUNT(*) FROM analysis_queue
		 WHERE chapter = ? AND exercise = ? AND status IN ('pending', 'processing')`,
		chapter, exercise,
	).Scan(&pendingCount)
	resp.Pending = pendingCount > 0

	// Fetch latest insight for this exercise (including verdict)
	var verdictInt int
	var insightTime string
	err2 := book.DB.QueryRow(
		`SELECT observation, misconception, strength, verdict, verdict_reason, proposed_fix, created_at FROM insights
		 WHERE chapter = ? AND exercise = ?
		 ORDER BY created_at DESC LIMIT 1`, chapter, exercise,
	).Scan(&resp.Observation, &resp.Misconception, &resp.Strength, &verdictInt, &resp.VerdictReason, &resp.ProposedFix, &insightTime)
	if err2 == nil {
		resp.Verdict = &verdictInt
	}

	// Fetch latest error analysis — only if it's from the same run or newer than the insight
	var errorTime string
	book.DB.QueryRow(
		`SELECT error_type, analysis, created_at FROM error_history
		 WHERE chapter = ? AND exercise = ?
		 ORDER BY created_at DESC LIMIT 1`, chapter, exercise,
	).Scan(&resp.ErrorType, &resp.ErrorAnalysis, &errorTime)
	// Clear stale error data: if the insight is newer, the error was from a previous run
	if insightTime != "" && errorTime != "" && insightTime > errorTime {
		resp.ErrorType = ""
		resp.ErrorAnalysis = ""
	}

	jsonResponse(w, resp, http.StatusOK)
}

// ─── HTTP Handlers ──────────────────────────────────────────────────────────

func jsonResponse(w http.ResponseWriter, data any, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func jsonError(w http.ResponseWriter, msg string, status int) {
	jsonResponse(w, map[string]string{"error": msg}, status)
}

func handleConfig(w http.ResponseWriter, r *http.Request) {
	book, err := getBook(r)
	if err != nil {
		jsonError(w, err.Error(), http.StatusNotFound)
		return
	}
	jsonResponse(w, book.Config, http.StatusOK)
}

func handleListChapters(w http.ResponseWriter, r *http.Request) {
	book, err := getBook(r)
	if err != nil {
		jsonError(w, err.Error(), http.StatusNotFound)
		return
	}
	chapters, err := listChapters(book)
	if err != nil {
		jsonError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	jsonResponse(w, chapters, http.StatusOK)
}

func handleGetChapter(w http.ResponseWriter, r *http.Request) {
	book, err := getBook(r)
	if err != nil {
		jsonError(w, err.Error(), http.StatusNotFound)
		return
	}
	slug := r.PathValue("slug")
	ch, err := loadChapter(book, slug)
	if err != nil {
		jsonError(w, "Chapter not found", http.StatusNotFound)
		return
	}
	jsonResponse(w, ch, http.StatusOK)
}

func handleGenerateChapter(w http.ResponseWriter, r *http.Request) {
	book, err := getBook(r)
	if err != nil {
		jsonError(w, err.Error(), http.StatusNotFound)
		return
	}
	var req GenerateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, "Invalid request", http.StatusBadRequest)
		return
	}

	if req.Topic == "" {
		jsonError(w, "Topic is required", http.StatusBadRequest)
		return
	}
	if req.Difficulty == "" {
		req.Difficulty = "beginner"
	}
	if req.Num == 0 {
		// Auto-assign next number
		chapters, _ := listChapters(book)
		req.Num = len(chapters) + 1
	}

	slug, err := generateChapter(book, req.Topic, req.Difficulty, req.Num)
	if err != nil {
		jsonError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	ch, err := loadChapter(book, slug)
	if err != nil {
		jsonError(w, "Generated but failed to load chapter", http.StatusInternalServerError)
		return
	}

	jsonResponse(w, ch, http.StatusCreated)
}

func handleGenerateChapterStream(w http.ResponseWriter, r *http.Request) {
	book, err := getBook(r)
	if err != nil {
		jsonError(w, err.Error(), http.StatusNotFound)
		return
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		jsonError(w, "Streaming not supported", http.StatusInternalServerError)
		return
	}

	var req GenerateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, "Invalid request", http.StatusBadRequest)
		return
	}
	if req.Topic == "" {
		jsonError(w, "Topic is required", http.StatusBadRequest)
		return
	}
	if req.Difficulty == "" {
		req.Difficulty = "beginner"
	}
	if req.Num == 0 {
		chapters, _ := listChapters(book)
		req.Num = len(chapters) + 1
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	var mu sync.Mutex
	sendEvent := func(evt map[string]interface{}) {
		mu.Lock()
		defer mu.Unlock()
		data, _ := json.Marshal(evt)
		fmt.Fprintf(w, "data: %s\n\n", data)
		flusher.Flush()
	}

	sendProgress := func(stage string, progress int) {
		sendEvent(map[string]interface{}{"stage": stage, "progress": progress})
	}

	sendProgress("Preparing chapter...", 5)

	// Channels for incremental delivery
	theoryCh := make(chan *SolutionResult, 1)
	exerciseCh := make(chan Exercise, 5)

	type genResult struct {
		slug string
		sol  *SolutionResult
		err  error
	}
	done := make(chan genResult, 1)

	go func() {
		slug, sol, err := generateChapterV2(book, req.Topic, req.Difficulty, req.Num, sendProgress, theoryCh, exerciseCh)
		close(exerciseCh)
		done <- genResult{slug, sol, err}
	}()

	// Event loop: process theory, exercises, and completion
	theorySent := false
	exercisesDone := false

	for {
		select {
		case sol := <-theoryCh:
			if sol != nil && !theorySent {
				metaJSON, _ := json.Marshal(sol.Meta)
				sendEvent(map[string]interface{}{
					"stage":    "Solution verified — creating exercises...",
					"progress": 45,
					"meta":     json.RawMessage(metaJSON),
					"theory":   sol.Theory,
				})
				theorySent = true
			}
			theoryCh = nil // prevent re-read

		case ex, ok := <-exerciseCh:
			if !ok {
				exercisesDone = true
				exerciseCh = nil
				continue
			}
			exJSON, _ := json.Marshal(ex)
			sendEvent(map[string]interface{}{
				"stage":    fmt.Sprintf("Exercise %d ready", ex.Number),
				"progress": 50 + (ex.Number * 9),
				"exercise": json.RawMessage(exJSON),
			})

		case result := <-done:
			if result.err != nil {
				sendEvent(map[string]interface{}{
					"stage":    "Generation failed",
					"progress": 100,
					"error":    result.err.Error(),
				})
				return
			}

			// Drain any remaining exercises
			if !exercisesDone {
				for ex := range exerciseCh {
					exJSON, _ := json.Marshal(ex)
					sendEvent(map[string]interface{}{
						"stage":    fmt.Sprintf("Exercise %d ready", ex.Number),
						"progress": 50 + (ex.Number * 9),
						"exercise": json.RawMessage(exJSON),
					})
				}
			}

			// Send final event with full chapter data
			sendProgress("Saving chapter...", 98)
			ch, err := loadChapter(book, result.slug)
			if err != nil {
				sendEvent(map[string]interface{}{
					"stage":    "Failed to load chapter",
					"progress": 100,
					"error":    err.Error(),
				})
				return
			}
			chJSON, _ := json.Marshal(ch)
			sendEvent(map[string]interface{}{
				"stage":    "Done!",
				"progress": 100,
				"chapter":  json.RawMessage(chJSON),
			})
			return
		}
	}
}

func handleGetSolution(w http.ResponseWriter, r *http.Request) {
	book, err := getBook(r)
	if err != nil {
		jsonError(w, err.Error(), http.StatusNotFound)
		return
	}
	chapter := r.PathValue("chapter")
	exercise := r.PathValue("exercise")

	path := filepath.Join(book.Dir, "data", "solutions", chapter, exercise+book.Config.FileExtension)
	data, err := os.ReadFile(path)
	if err != nil {
		jsonResponse(w, map[string]string{"code": ""}, http.StatusOK)
		return
	}
	jsonResponse(w, map[string]string{"code": string(data)}, http.StatusOK)
}

func handlePutSolution(w http.ResponseWriter, r *http.Request) {
	book, err := getBook(r)
	if err != nil {
		jsonError(w, err.Error(), http.StatusNotFound)
		return
	}
	chapter := r.PathValue("chapter")
	exercise := r.PathValue("exercise")

	var body struct {
		Code string `json:"code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		jsonError(w, "Invalid request", http.StatusBadRequest)
		return
	}

	dir := filepath.Join(book.Dir, "data", "solutions", chapter)
	os.MkdirAll(dir, 0755)

	path := filepath.Join(dir, exercise+book.Config.FileExtension)
	if err := os.WriteFile(path, []byte(body.Code), 0644); err != nil {
		jsonError(w, "Failed to save solution", http.StatusInternalServerError)
		return
	}

	jsonResponse(w, map[string]string{"status": "saved"}, http.StatusOK)
}

func handleRun(w http.ResponseWriter, r *http.Request) {
	book, err := getBook(r)
	if err != nil {
		jsonError(w, err.Error(), http.StatusNotFound)
		return
	}
	var req RunRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, "Invalid request", http.StatusBadRequest)
		return
	}

	log.Printf("[Run] book=%s chapter=%q exercise=%q codeLen=%d", book.Slug, req.Chapter, req.Exercise, len(req.Code))
	if req.Debug != "" {
		log.Printf("[Run][client-debug] %s ua=%q", req.Debug, r.UserAgent())
	}

	result := runCode(book, req.Code)
	jsonResponse(w, result, http.StatusOK)

	// Log celebration eligibility for debugging
	if req.Chapter != "" && req.Exercise != "" && result.ExitCode == 0 {
		expectedOutput := getExpectedOutput(book, req.Chapter, req.Exercise)
		actualTrimmed := strings.TrimSpace(result.Output)
		expectedTrimmed := strings.TrimSpace(expectedOutput)
		outputMatch := expectedTrimmed != "" && expectedTrimmed != "(not available)" && expectedTrimmed != "(not defined)" && actualTrimmed == expectedTrimmed

		book.Progress.mu.RLock()
		status := ""
		if ep := book.Progress.Chapters[req.Chapter]; ep != nil {
			if p := ep[req.Exercise]; p != nil {
				status = p.Status
			}
		}
		book.Progress.mu.RUnlock()

		log.Printf("[Run] %s/%s exitCode=%d outputMatch=%v status=%q shouldCelebrate=%v",
			req.Chapter, req.Exercise, result.ExitCode, outputMatch, status, outputMatch && status != "completed")
	}

	// Cancel stale jobs, clear old annotations, queue fresh analysis
	if req.Chapter != "" && req.Exercise != "" {
		book.DB.Exec(`UPDATE analysis_queue SET status = 'cancelled' WHERE chapter = ? AND exercise = ? AND status IN ('pending', 'processing')`,
			req.Chapter, req.Exercise)
		book.DB.Exec(`DELETE FROM annotations WHERE chapter = ? AND exercise = ?`, req.Chapter, req.Exercise)
		output := result.Output
		if result.Error != "" {
			output += "\n" + result.Error
		}
		// Use formatted code (post-gofmt) so Claude doesn't comment on formatting
		codeForAnalysis := req.Code
		if result.FormattedCode != "" {
			codeForAnalysis = result.FormattedCode
		}
		go queueAnalysis(book, req.Chapter, req.Exercise, codeForAnalysis, output, "run")
	}
}

func handleChat(w http.ResponseWriter, r *http.Request) {
	book, err := getBook(r)
	if err != nil {
		jsonError(w, err.Error(), http.StatusNotFound)
		return
	}
	var req ChatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, "Invalid request", http.StatusBadRequest)
		return
	}

	var systemPrompt string
	switch req.Mode {
	case "socratic":
		systemPrompt = fmt.Sprintf(socraticPrompt, book.Config.LanguageDisplayName)
	case "syntax":
		systemPrompt = fmt.Sprintf(syntaxPrompt, book.Config.LanguageDisplayName)
	case "discovery":
		systemPrompt = fmt.Sprintf(discoveryPrompt, book.Config.LanguageDisplayName)
	default:
		jsonError(w, "Invalid mode. Use: socratic, syntax, or discovery", http.StatusBadRequest)
		return
	}

	// Build context-rich user message
	var contextParts []string
	if req.Chapter != "" {
		contextParts = append(contextParts, fmt.Sprintf("Current chapter: %s", req.Chapter))
	}
	if req.Exercise != "" {
		contextParts = append(contextParts, fmt.Sprintf("Current exercise: %s", req.Exercise))
	}
	if req.Code != "" {
		contextParts = append(contextParts, fmt.Sprintf("My current code:\n```%s\n%s\n```", book.Config.Language, req.Code))
	}

	// For discovery mode: inject conversation history into system prompt (high priority)
	// and keep profile data brief in the user message
	if req.Mode == "discovery" {
		convoCtx := getConversationContext(book)
		if convoCtx != "" {
			systemPrompt += "\n\n## Student's Learning Journey (IMPORTANT — use this to personalize your suggestions)\n" + convoCtx
		}

		// Compact profile summary instead of raw JSON dumps
		skills := getAllSkillsJSON(book)
		contextParts = append(contextParts, fmt.Sprintf("Skills: %s", skills))
	} else {
		// For non-discovery modes, include conversation history inline
		if len(req.History) > 0 {
			hist := req.History
			if len(hist) > 10 {
				hist = hist[len(hist)-10:]
			}
			var parts []string
			for _, m := range hist {
				parts = append(parts, fmt.Sprintf("%s: %s", m.Role, m.Content))
			}
			contextParts = append(contextParts, "Conversation so far:\n"+strings.Join(parts, "\n"))
		}
	}

	userMsg := req.Message
	if len(contextParts) > 0 {
		userMsg = strings.Join(contextParts, "\n") + "\n\n" + req.Message
	}

	if req.Mode == "discovery" {
		log.Printf("[Chat/discovery] system prompt length: %d, message length: %d", len(systemPrompt), len(userMsg))
		// Log the conversation context portion (after the base prompt)
		baseLen := len(fmt.Sprintf(discoveryPrompt, book.Config.LanguageDisplayName))
		if len(systemPrompt) > baseLen {
			convoSection := systemPrompt[baseLen:]
			log.Printf("[Chat/discovery] conversation context injected (%d chars): %s", len(convoSection), convoSection)
		}
	}

	response, err := callClaude(systemPrompt, userMsg)
	if err != nil {
		jsonError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	jsonResponse(w, ChatResponse{Response: response}, http.StatusOK)
}

func handleGetProgress(w http.ResponseWriter, r *http.Request) {
	book, err := getBook(r)
	if err != nil {
		jsonError(w, err.Error(), http.StatusNotFound)
		return
	}
	book.Progress.mu.RLock()
	defer book.Progress.mu.RUnlock()
	jsonResponse(w, book.Progress.Chapters, http.StatusOK)
}

func handleUpdateProgress(w http.ResponseWriter, r *http.Request) {
	book, err := getBook(r)
	if err != nil {
		jsonError(w, err.Error(), http.StatusNotFound)
		return
	}
	chapter := r.PathValue("chapter")
	exercise := r.PathValue("exercise")

	var body struct {
		Status   string `json:"status"`
		Attempts int    `json:"attempts"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		jsonError(w, "Invalid request", http.StatusBadRequest)
		return
	}

	book.Progress.mu.Lock()
	if book.Progress.Chapters[chapter] == nil {
		book.Progress.Chapters[chapter] = make(map[string]*ExerciseProgress)
	}

	existing := book.Progress.Chapters[chapter][exercise]
	if existing == nil {
		existing = &ExerciseProgress{}
	}

	if body.Status != "" {
		existing.Status = body.Status
	}
	if body.Attempts > 0 {
		existing.Attempts = body.Attempts
	} else if body.Status != "" {
		existing.Attempts++
	}
	existing.UpdatedAt = time.Now().Format(time.RFC3339)
	book.Progress.Chapters[chapter][exercise] = existing
	book.Progress.mu.Unlock()

	saveProgress(book)

	// Queue mastery analysis when marking complete
	if body.Status == "completed" {
		go func() {
			path := filepath.Join(book.Dir, "data", "solutions", chapter, exercise+book.Config.FileExtension)
			code, err := os.ReadFile(path)
			if err != nil {
				return
			}
			queueAnalysis(book, chapter, exercise, string(code), "", "complete")
		}()
	}

	jsonResponse(w, existing, http.StatusOK)
}

// ─── Profile API Handlers ───────────────────────────────────────────────────

func handleProfileSkills(w http.ResponseWriter, r *http.Request) {
	book, err := getBook(r)
	if err != nil {
		jsonError(w, err.Error(), http.StatusNotFound)
		return
	}
	rows, err := book.DB.Query(`SELECT topic, score, confidence, updated_at FROM skills ORDER BY score DESC`)
	if err != nil {
		jsonError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var skills []map[string]interface{}
	for rows.Next() {
		var topic, updatedAt string
		var score, confidence float64
		rows.Scan(&topic, &score, &confidence, &updatedAt)
		skills = append(skills, map[string]interface{}{
			"topic": topic, "score": score, "confidence": confidence, "updatedAt": updatedAt,
		})
	}
	if skills == nil {
		skills = []map[string]interface{}{}
	}
	jsonResponse(w, skills, http.StatusOK)
}

func handleProfileErrors(w http.ResponseWriter, r *http.Request) {
	book, err := getBook(r)
	if err != nil {
		jsonError(w, err.Error(), http.StatusNotFound)
		return
	}
	rows, err := book.DB.Query(
		`SELECT id, chapter, exercise, error_output, error_type, analysis, created_at
		 FROM error_history ORDER BY created_at DESC LIMIT 50`)
	if err != nil {
		jsonError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var errors []map[string]interface{}
	for rows.Next() {
		var id int
		var ch, ex, output, errType, analysis, createdAt string
		rows.Scan(&id, &ch, &ex, &output, &errType, &analysis, &createdAt)
		errors = append(errors, map[string]interface{}{
			"id": id, "chapter": ch, "exercise": ex, "errorOutput": output,
			"errorType": errType, "analysis": analysis, "createdAt": createdAt,
		})
	}
	if errors == nil {
		errors = []map[string]interface{}{}
	}
	jsonResponse(w, errors, http.StatusOK)
}

func handleProfileErrorsForExercise(w http.ResponseWriter, r *http.Request) {
	book, err := getBook(r)
	if err != nil {
		jsonError(w, err.Error(), http.StatusNotFound)
		return
	}
	chapter := r.PathValue("chapter")
	exercise := r.PathValue("exercise")

	rows, err := book.DB.Query(
		`SELECT id, error_output, error_type, analysis, created_at
		 FROM error_history WHERE chapter = ? AND exercise = ?
		 ORDER BY created_at DESC LIMIT 20`, chapter, exercise)
	if err != nil {
		jsonError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var errors []map[string]interface{}
	for rows.Next() {
		var id int
		var output, errType, analysis, createdAt string
		rows.Scan(&id, &output, &errType, &analysis, &createdAt)
		errors = append(errors, map[string]interface{}{
			"id": id, "errorOutput": output, "errorType": errType,
			"analysis": analysis, "createdAt": createdAt,
		})
	}
	if errors == nil {
		errors = []map[string]interface{}{}
	}
	jsonResponse(w, errors, http.StatusOK)
}

func handleProfileInsights(w http.ResponseWriter, r *http.Request) {
	book, err := getBook(r)
	if err != nil {
		jsonError(w, err.Error(), http.StatusNotFound)
		return
	}
	rows, err := book.DB.Query(
		`SELECT id, chapter, exercise, trigger_type, observation, misconception, strength, created_at
		 FROM insights ORDER BY created_at DESC LIMIT 50`)
	if err != nil {
		jsonError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var insights []map[string]interface{}
	for rows.Next() {
		var id int
		var ch, ex, trigger, obs, misc, str, createdAt string
		rows.Scan(&id, &ch, &ex, &trigger, &obs, &misc, &str, &createdAt)
		insights = append(insights, map[string]interface{}{
			"id": id, "chapter": ch, "exercise": ex, "trigger": trigger,
			"observation": obs, "misconception": misc, "strength": str, "createdAt": createdAt,
		})
	}
	if insights == nil {
		insights = []map[string]interface{}{}
	}
	jsonResponse(w, insights, http.StatusOK)
}

func handleProfileInsightsForExercise(w http.ResponseWriter, r *http.Request) {
	book, err := getBook(r)
	if err != nil {
		jsonError(w, err.Error(), http.StatusNotFound)
		return
	}
	chapter := r.PathValue("chapter")
	exercise := r.PathValue("exercise")

	rows, err := book.DB.Query(
		`SELECT id, trigger_type, observation, misconception, strength, created_at
		 FROM insights WHERE chapter = ? AND exercise = ?
		 ORDER BY created_at DESC LIMIT 20`, chapter, exercise)
	if err != nil {
		jsonError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var insights []map[string]interface{}
	for rows.Next() {
		var id int
		var trigger, obs, misc, str, createdAt string
		rows.Scan(&id, &trigger, &obs, &misc, &str, &createdAt)
		insights = append(insights, map[string]interface{}{
			"id": id, "trigger": trigger, "observation": obs,
			"misconception": misc, "strength": str, "createdAt": createdAt,
		})
	}
	if insights == nil {
		insights = []map[string]interface{}{}
	}
	jsonResponse(w, insights, http.StatusOK)
}

func handleProfileTodos(w http.ResponseWriter, r *http.Request) {
	book, err := getBook(r)
	if err != nil {
		jsonError(w, err.Error(), http.StatusNotFound)
		return
	}
	statusFilter := r.URL.Query().Get("status")
	query := `SELECT id, topic, description, priority, status, created_at FROM learning_todos`
	var args []interface{}
	if statusFilter != "" {
		query += ` WHERE status = ?`
		args = append(args, statusFilter)
	}
	query += ` ORDER BY priority DESC, created_at DESC`

	rows, err := book.DB.Query(query, args...)
	if err != nil {
		jsonError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var todos []map[string]interface{}
	for rows.Next() {
		var id, priority int
		var topic, desc, status, createdAt string
		rows.Scan(&id, &topic, &desc, &priority, &status, &createdAt)
		todos = append(todos, map[string]interface{}{
			"id": id, "topic": topic, "description": desc,
			"priority": priority, "status": status, "createdAt": createdAt,
		})
	}
	if todos == nil {
		todos = []map[string]interface{}{}
	}
	jsonResponse(w, todos, http.StatusOK)
}

func handleProfileUpdateTodo(w http.ResponseWriter, r *http.Request) {
	book, err := getBook(r)
	if err != nil {
		jsonError(w, err.Error(), http.StatusNotFound)
		return
	}
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		jsonError(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	var body struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		jsonError(w, "Invalid request", http.StatusBadRequest)
		return
	}
	if body.Status != "pending" && body.Status != "done" {
		jsonError(w, "Status must be 'pending' or 'done'", http.StatusBadRequest)
		return
	}

	_, err = book.DB.Exec(`UPDATE learning_todos SET status = ? WHERE id = ?`, body.Status, id)
	if err != nil {
		jsonError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	jsonResponse(w, map[string]string{"status": "updated"}, http.StatusOK)
}

func handleProfileSuggestions(w http.ResponseWriter, r *http.Request) {
	book, err := getBook(r)
	if err != nil {
		jsonError(w, err.Error(), http.StatusNotFound)
		return
	}
	rows, err := book.DB.Query(
		`SELECT id, topic, reason, difficulty, generated, created_at
		 FROM chapter_suggestions ORDER BY created_at DESC`)
	if err != nil {
		jsonError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var suggestions []map[string]interface{}
	for rows.Next() {
		var id, generated int
		var topic, reason, difficulty, createdAt string
		rows.Scan(&id, &topic, &reason, &difficulty, &generated, &createdAt)
		suggestions = append(suggestions, map[string]interface{}{
			"id": id, "topic": topic, "reason": reason,
			"difficulty": difficulty, "generated": generated > 0, "createdAt": createdAt,
		})
	}
	if suggestions == nil {
		suggestions = []map[string]interface{}{}
	}
	jsonResponse(w, suggestions, http.StatusOK)
}

func handleProfileGenerateSuggestion(w http.ResponseWriter, r *http.Request) {
	book, err := getBook(r)
	if err != nil {
		jsonError(w, err.Error(), http.StatusNotFound)
		return
	}
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		jsonError(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	var topic, difficulty string
	err = book.DB.QueryRow(
		`SELECT topic, difficulty FROM chapter_suggestions WHERE id = ?`, id,
	).Scan(&topic, &difficulty)
	if err != nil {
		jsonError(w, "Suggestion not found", http.StatusNotFound)
		return
	}

	// Auto-assign next chapter number
	chapList, _ := listChapters(book)
	num := len(chapList) + 1

	slug, err := generateChapter(book, topic, difficulty, num)
	if err != nil {
		jsonError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	book.DB.Exec(`UPDATE chapter_suggestions SET generated = 1 WHERE id = ?`, id)

	ch, err := loadChapter(book, slug)
	if err != nil {
		jsonError(w, "Generated but failed to load chapter", http.StatusInternalServerError)
		return
	}

	jsonResponse(w, ch, http.StatusCreated)
}

func handleProfileSummary(w http.ResponseWriter, r *http.Request) {
	book, err := getBook(r)
	if err != nil {
		jsonError(w, err.Error(), http.StatusNotFound)
		return
	}
	summary := map[string]interface{}{}

	var avgScore sql.NullFloat64
	book.DB.QueryRow(`SELECT AVG(score) FROM skills`).Scan(&avgScore)
	if avgScore.Valid {
		summary["avgScore"] = avgScore.Float64
	} else {
		summary["avgScore"] = 0
	}

	var totalErrors int
	book.DB.QueryRow(`SELECT COUNT(*) FROM error_history`).Scan(&totalErrors)
	summary["totalErrors"] = totalErrors

	var totalInsights int
	book.DB.QueryRow(`SELECT COUNT(*) FROM insights`).Scan(&totalInsights)
	summary["totalInsights"] = totalInsights

	var pendingTodos int
	book.DB.QueryRow(`SELECT COUNT(*) FROM learning_todos WHERE status = 'pending'`).Scan(&pendingTodos)
	summary["pendingTodos"] = pendingTodos

	// Weakest skills (bottom 3)
	rows, err := book.DB.Query(`SELECT topic, score FROM skills ORDER BY score ASC LIMIT 3`)
	if err == nil {
		defer rows.Close()
		var weakest []map[string]interface{}
		for rows.Next() {
			var topic string
			var score float64
			rows.Scan(&topic, &score)
			weakest = append(weakest, map[string]interface{}{"topic": topic, "score": score})
		}
		if weakest == nil {
			weakest = []map[string]interface{}{}
		}
		summary["weakestSkills"] = weakest
	} else {
		summary["weakestSkills"] = []map[string]interface{}{}
	}

	// Strongest skills (top 3)
	rows2, err := book.DB.Query(`SELECT topic, score FROM skills ORDER BY score DESC LIMIT 3`)
	if err == nil {
		defer rows2.Close()
		var strongest []map[string]interface{}
		for rows2.Next() {
			var topic string
			var score float64
			rows2.Scan(&topic, &score)
			strongest = append(strongest, map[string]interface{}{"topic": topic, "score": score})
		}
		if strongest == nil {
			strongest = []map[string]interface{}{}
		}
		summary["strongestSkills"] = strongest
	} else {
		summary["strongestSkills"] = []map[string]interface{}{}
	}

	jsonResponse(w, summary, http.StatusOK)
}

// ─── Conversation Persistence ────────────────────────────────────────────────

func handleSaveConversation(w http.ResponseWriter, r *http.Request) {
	book, err := getBook(r)
	if err != nil {
		jsonError(w, err.Error(), http.StatusNotFound)
		return
	}
	var req struct {
		Mode     string `json:"mode"`
		Chapter  string `json:"chapter"`
		Exercise string `json:"exercise"`
		Role     string `json:"role"`
		Content  string `json:"content"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, "Invalid request", http.StatusBadRequest)
		return
	}
	_, err = book.DB.Exec(
		`INSERT INTO conversations (mode, chapter, exercise, role, content) VALUES (?, ?, ?, ?, ?)`,
		req.Mode, req.Chapter, req.Exercise, req.Role, req.Content,
	)
	if err != nil {
		jsonError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	jsonResponse(w, map[string]string{"status": "saved"}, http.StatusOK)
}

func handleGetConversations(w http.ResponseWriter, r *http.Request) {
	book, err := getBook(r)
	if err != nil {
		jsonError(w, err.Error(), http.StatusNotFound)
		return
	}
	chapter := r.URL.Query().Get("chapter")
	mode := r.URL.Query().Get("mode")

	query := `SELECT mode, chapter, exercise, role, content FROM conversations WHERE 1=1`
	var args []interface{}
	if chapter != "" {
		query += ` AND chapter = ?`
		args = append(args, chapter)
	}
	if mode != "" {
		query += ` AND mode = ?`
		args = append(args, mode)
	}
	query += ` ORDER BY created_at ASC`

	rows, err := book.DB.Query(query, args...)
	if err != nil {
		jsonError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var messages []map[string]string
	for rows.Next() {
		var mode, ch, ex, role, content string
		rows.Scan(&mode, &ch, &ex, &role, &content)
		messages = append(messages, map[string]string{
			"mode": mode, "chapter": ch, "exercise": ex, "role": role, "content": content,
		})
	}
	if messages == nil {
		messages = []map[string]string{}
	}
	log.Printf("[Conversations] Loaded %d messages (chapter=%q mode=%q)", len(messages), chapter, mode)
	jsonResponse(w, messages, http.StatusOK)
}

func getConversationContext(book *BookContext) string {
	// Only load conversations that represent the student's journey — not old AI-generated
	// success responses which would cause Claude to repeat itself
	rows, err := book.DB.Query(
		`SELECT mode, role, content FROM conversations
		 WHERE mode IN ('generate', 'socratic', 'syntax', 'discovery')
		 ORDER BY created_at ASC`)
	if err != nil {
		return ""
	}
	defer rows.Close()

	byMode := map[string][]string{}
	for rows.Next() {
		var mode, role, content string
		rows.Scan(&mode, &role, &content)
		byMode[mode] = append(byMode[mode], fmt.Sprintf("%s: %s", role, content))
	}

	if len(byMode) == 0 {
		return ""
	}

	var sb strings.Builder
	// Ordered iteration to keep output deterministic
	modeOrder := []struct {
		key   string
		label string
	}{
		{"generate", "How the student chose their learning path"},
		{"socratic", "Socratic tutoring conversations"},
		{"syntax", "Syntax help conversations"},
		{"discovery", "Previous next-steps discussions"},
	}
	for _, m := range modeOrder {
		msgs := byMode[m.key]
		if len(msgs) == 0 {
			continue
		}
		recent := msgs
		if len(recent) > 10 {
			recent = recent[len(recent)-10:]
		}
		sb.WriteString(fmt.Sprintf("\n[%s]\n", m.label))
		sb.WriteString(strings.Join(recent, "\n"))
		sb.WriteString("\n")
	}
	return sb.String()
}

// ─── Debug ──────────────────────────────────────────────────────────────────

func handleProfileTimeline(w http.ResponseWriter, r *http.Request) {
	book, err := getBook(r)
	if err != nil {
		jsonError(w, err.Error(), http.StatusNotFound)
		return
	}
	type TimelineEvent struct {
		Time      string `json:"time"`
		Type      string `json:"type"` // "insight", "error", "milestone", "conversation"
		Chapter   string `json:"chapter"`
		Exercise  string `json:"exercise"`
		Title     string `json:"title"`
		Detail    string `json:"detail,omitempty"`
		ErrorType string `json:"errorType,omitempty"`
		Trigger   string `json:"trigger,omitempty"`
	}

	var events []TimelineEvent

	// Insights
	rows, err := book.DB.Query(
		`SELECT chapter, exercise, trigger_type, observation, misconception, strength, created_at
		 FROM insights ORDER BY created_at DESC`)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var ch, ex, trigger, obs, misc, str, createdAt string
			rows.Scan(&ch, &ex, &trigger, &obs, &misc, &str, &createdAt)
			title := obs
			if len(title) > 120 {
				title = title[:120] + "..."
			}
			detail := ""
			if misc != "" {
				detail = "Misconception: " + misc
			} else if str != "" {
				detail = "Strength: " + str
			}
			events = append(events, TimelineEvent{
				Time: createdAt, Type: "insight", Chapter: ch, Exercise: ex,
				Title: title, Detail: detail, Trigger: trigger,
			})
		}
	}

	// Errors
	rows2, err := book.DB.Query(
		`SELECT chapter, exercise, error_type, analysis, created_at
		 FROM error_history ORDER BY created_at DESC`)
	if err == nil {
		defer rows2.Close()
		for rows2.Next() {
			var ch, ex, errType, analysis, createdAt string
			rows2.Scan(&ch, &ex, &errType, &analysis, &createdAt)
			title := analysis
			if len(title) > 120 {
				title = title[:120] + "..."
			}
			events = append(events, TimelineEvent{
				Time: createdAt, Type: "error", Chapter: ch, Exercise: ex,
				Title: title, ErrorType: errType,
			})
		}
	}

	// Progress milestones (exercise completions)
	book.Progress.mu.RLock()
	for ch, exercises := range book.Progress.Chapters {
		for ex, p := range exercises {
			if p.Status == "completed" {
				events = append(events, TimelineEvent{
					Time:    p.UpdatedAt,
					Type:    "milestone",
					Chapter: ch, Exercise: ex,
					Title:   fmt.Sprintf("Completed %s/%s in %d attempts", ch, ex, p.Attempts),
				})
			}
		}
	}
	book.Progress.mu.RUnlock()

	// Sort by time descending (most recent first)
	sort.Slice(events, func(i, j int) bool {
		return events[i].Time > events[j].Time
	})

	// Limit to 100 most recent
	if len(events) > 100 {
		events = events[:100]
	}

	// Also build stats
	var totalAttempts int
	var completedExercises int
	var totalExercises int
	book.Progress.mu.RLock()
	for _, exercises := range book.Progress.Chapters {
		for _, p := range exercises {
			totalExercises++
			totalAttempts += p.Attempts
			if p.Status == "completed" {
				completedExercises++
			}
		}
	}
	book.Progress.mu.RUnlock()

	var compileErrors, logicErrors, runtimeErrors int
	book.DB.QueryRow(`SELECT COUNT(*) FROM error_history WHERE error_type = 'compile'`).Scan(&compileErrors)
	book.DB.QueryRow(`SELECT COUNT(*) FROM error_history WHERE error_type = 'logic'`).Scan(&logicErrors)
	book.DB.QueryRow(`SELECT COUNT(*) FROM error_history WHERE error_type = 'runtime'`).Scan(&runtimeErrors)

	jsonResponse(w, map[string]interface{}{
		"events": events,
		"stats": map[string]interface{}{
			"totalAttempts":      totalAttempts,
			"completedExercises": completedExercises,
			"totalExercises":     totalExercises,
			"compileErrors":      compileErrors,
			"logicErrors":        logicErrors,
			"runtimeErrors":      runtimeErrors,
		},
	}, http.StatusOK)
}

func handleProfileSkillHistory(w http.ResponseWriter, r *http.Request) {
	book, err := getBook(r)
	if err != nil {
		jsonError(w, err.Error(), http.StatusNotFound)
		return
	}
	rows, err := book.DB.Query(
		`SELECT topic, score, created_at FROM skill_history ORDER BY created_at ASC`)
	if err != nil {
		jsonError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var history []map[string]interface{}
	for rows.Next() {
		var topic, createdAt string
		var score float64
		rows.Scan(&topic, &score, &createdAt)
		history = append(history, map[string]interface{}{
			"topic": topic, "score": score, "time": createdAt,
		})
	}
	if history == nil {
		history = []map[string]interface{}{}
	}
	jsonResponse(w, history, http.StatusOK)
}

func handleDebugRunCheck(w http.ResponseWriter, r *http.Request) {
	book, err := getBook(r)
	if err != nil {
		jsonError(w, err.Error(), http.StatusNotFound)
		return
	}
	chapter := r.URL.Query().Get("chapter")
	exercise := r.URL.Query().Get("exercise")
	if chapter == "" || exercise == "" {
		jsonError(w, "chapter and exercise query params required", http.StatusBadRequest)
		return
	}

	// Load the solution code
	path := filepath.Join(book.Dir, "data", "solutions", chapter, exercise+book.Config.FileExtension)
	code, err := os.ReadFile(path)
	if err != nil {
		jsonError(w, "No solution file found: "+path, http.StatusNotFound)
		return
	}

	// Run it
	result := runCode(book, string(code))

	// Compare with expected
	expected := getExpectedOutput(book, chapter, exercise)
	actualTrimmed := strings.TrimSpace(result.Output)
	expectedTrimmed := strings.TrimSpace(expected)
	outputMatch := expectedTrimmed != "" && expectedTrimmed != "(not available)" && expectedTrimmed != "(not defined)" && actualTrimmed == expectedTrimmed

	// Check progress
	book.Progress.mu.RLock()
	status := ""
	if ep := book.Progress.Chapters[chapter]; ep != nil {
		if p := ep[exercise]; p != nil {
			status = p.Status
		}
	}
	book.Progress.mu.RUnlock()

	shouldCelebrate := outputMatch && status != "completed"

	jsonResponse(w, map[string]interface{}{
		"chapter":         chapter,
		"exercise":        exercise,
		"exitCode":        result.ExitCode,
		"outputMatch":     outputMatch,
		"status":          status,
		"shouldCelebrate": shouldCelebrate,
		"actualLen":       len(actualTrimmed),
		"expectedLen":     len(expectedTrimmed),
	}, http.StatusOK)
}

func handleDebugContext(w http.ResponseWriter, r *http.Request) {
	book, err := getBook(r)
	if err != nil {
		jsonError(w, err.Error(), http.StatusNotFound)
		return
	}
	// Shows what context would be sent to Claude for the success/generate modal
	rows, err := book.DB.Query(`SELECT mode, chapter, exercise, role, content FROM conversations ORDER BY created_at ASC`)
	if err != nil {
		jsonError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	byMode := map[string][]map[string]string{}
	for rows.Next() {
		var mode, ch, ex, role, content string
		rows.Scan(&mode, &ch, &ex, &role, &content)
		byMode[mode] = append(byMode[mode], map[string]string{
			"role": role, "content": content, "chapter": ch, "exercise": ex,
		})
	}

	jsonResponse(w, map[string]interface{}{
		"conversations": byMode,
		"skills":        getAllSkillsJSON(book),
		"insights":      getRecentInsightsJSON(book, 5),
		"todos":         getPendingTodosJSON(book),
	}, http.StatusOK)
}

// ─── Book Management Handlers ───────────────────────────────────────────────

func handleListBooks(w http.ResponseWriter, r *http.Request) {
	bookRegistryMu.RLock()
	defer bookRegistryMu.RUnlock()
	var books []map[string]interface{}
	for _, book := range bookRegistry {
		chapters, _ := listChapters(book)
		resumePoint := getResumePoint(book)

		// Compute progress stats
		var completedExercises, totalExercises int
		book.Progress.mu.RLock()
		for _, ch := range chapters {
			for i := 1; i <= ch.ExerciseCount; i++ {
				totalExercises++
				exKey := fmt.Sprintf("exercise-%d", i)
				if chProg, ok := book.Progress.Chapters[ch.Slug]; ok {
					if p, ok := chProg[exKey]; ok && p.Status == "completed" {
						completedExercises++
					}
				}
			}
		}
		book.Progress.mu.RUnlock()

		progressPct := 0
		if totalExercises > 0 {
			progressPct = completedExercises * 100 / totalExercises
		}

		books = append(books, map[string]interface{}{
			"slug":                book.Slug,
			"title":               book.Meta.Title,
			"description":         book.Meta.Description,
			"icon":                book.Meta.Icon,
			"language":            book.Meta.Language,
			"languageDisplayName": book.Meta.LanguageDisplayName,
			"resumePoint":         resumePoint,
			"stats": map[string]interface{}{
				"totalChapters":      len(chapters),
				"totalExercises":     totalExercises,
				"completedExercises": completedExercises,
				"progressPercent":    progressPct,
			},
		})
	}
	if books == nil {
		books = []map[string]interface{}{}
	}
	jsonResponse(w, books, http.StatusOK)
}

func handleGetBookInfo(w http.ResponseWriter, r *http.Request) {
	book, err := getBook(r)
	if err != nil {
		jsonError(w, err.Error(), http.StatusNotFound)
		return
	}
	chapters, _ := listChapters(book)
	resumePoint := getResumePoint(book)

	var completedExercises, totalExercises int
	book.Progress.mu.RLock()
	for _, ch := range chapters {
		for i := 1; i <= ch.ExerciseCount; i++ {
			totalExercises++
			exKey := fmt.Sprintf("exercise-%d", i)
			if chProg, ok := book.Progress.Chapters[ch.Slug]; ok {
				if p, ok := chProg[exKey]; ok && p.Status == "completed" {
					completedExercises++
				}
			}
		}
	}
	book.Progress.mu.RUnlock()

	progressPct := 0
	if totalExercises > 0 {
		progressPct = completedExercises * 100 / totalExercises
	}

	jsonResponse(w, map[string]interface{}{
		"slug":                book.Slug,
		"title":               book.Meta.Title,
		"description":         book.Meta.Description,
		"icon":                book.Meta.Icon,
		"language":            book.Meta.Language,
		"languageDisplayName": book.Meta.LanguageDisplayName,
		"config":              book.Config,
		"resumePoint":         resumePoint,
		"stats": map[string]interface{}{
			"totalChapters":      len(chapters),
			"totalExercises":     totalExercises,
			"completedExercises": completedExercises,
			"progressPercent":    progressPct,
		},
	}, http.StatusOK)
}

func handleCreateBook(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		jsonError(w, "Streaming not supported", http.StatusInternalServerError)
		return
	}

	var req struct {
		Description string `json:"description"`
		Title       string `json:"title"`
		Icon        string `json:"icon"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, "Invalid request", http.StatusBadRequest)
		return
	}
	if req.Description == "" {
		jsonError(w, "description is required", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	sendEvent := func(evt map[string]interface{}) {
		data, _ := json.Marshal(evt)
		fmt.Fprintf(w, "data: %s\n\n", data)
		flusher.Flush()
	}

	sendEvent(map[string]interface{}{"stage": "Designing your book with AI...", "progress": 10})

	// Ask Claude to design the book structure from the description
	architectPrompt := `You are a book architect for a programming exercises platform.
Given a user's description of what they want to learn, output a JSON object with:
- "language": lowercase language id (e.g. "go", "python", "rust", "javascript")
- "languageDisplayName": human-readable name (e.g. "Go", "Python", "Rust", "JavaScript")
- "fileExtension": file extension including dot (e.g. ".go", ".py", ".rs", ".js")
- "monacoLanguageId": Monaco editor language id (e.g. "go", "python", "rust", "javascript")
- "runCommand": array of strings to run a solution file (e.g. ["go", "run", "solution.go"] or ["python3", "solution.py"])
- "starterTemplate": a starter code template for this language
- "title": a short descriptive title for the book (if user didn't provide one)
- "icon": a single emoji icon for the book (if user didn't provide one)
- "firstChapterTopic": the topic for the first chapter to generate (e.g. "Variables and Basic Types")
- "firstChapterDifficulty": difficulty level ("beginner", "intermediate", "advanced")

Output ONLY valid JSON, no markdown fences, no explanation.`

	userMsg := fmt.Sprintf("Description: %s", req.Description)
	if req.Title != "" {
		userMsg += fmt.Sprintf("\nPreferred title: %s", req.Title)
	}
	if req.Icon != "" {
		userMsg += fmt.Sprintf("\nPreferred icon: %s", req.Icon)
	}

	aiResp, err := callClaude(architectPrompt, userMsg, 60*time.Second)
	if err != nil {
		sendEvent(map[string]interface{}{"stage": "AI design failed", "progress": 100, "error": err.Error()})
		return
	}

	// Parse AI response
	var bookPlan struct {
		Language            string   `json:"language"`
		LanguageDisplayName string   `json:"languageDisplayName"`
		FileExtension       string   `json:"fileExtension"`
		MonacoLanguageID    string   `json:"monacoLanguageId"`
		RunCommand          []string `json:"runCommand"`
		StarterTemplate     string   `json:"starterTemplate"`
		Title               string   `json:"title"`
		Icon                string   `json:"icon"`
		FirstChapterTopic   string   `json:"firstChapterTopic"`
		FirstChapterDiff    string   `json:"firstChapterDifficulty"`
	}
	// Strip markdown fences if present
	cleaned := strings.TrimSpace(aiResp)
	if strings.HasPrefix(cleaned, "```") {
		lines := strings.Split(cleaned, "\n")
		if len(lines) > 2 {
			cleaned = strings.Join(lines[1:len(lines)-1], "\n")
		}
	}
	if err := json.Unmarshal([]byte(cleaned), &bookPlan); err != nil {
		sendEvent(map[string]interface{}{"stage": "Failed to parse AI response", "progress": 100, "error": err.Error()})
		return
	}

	if bookPlan.Language == "" {
		sendEvent(map[string]interface{}{"stage": "AI did not return a language", "progress": 100, "error": "missing language"})
		return
	}

	sendEvent(map[string]interface{}{"stage": fmt.Sprintf("Creating %s book...", bookPlan.LanguageDisplayName), "progress": 25})

	slug := bookPlan.Language + "-exercises"
	bookRegistryMu.RLock()
	_, exists := bookRegistry[slug]
	if exists {
		// De-dupe: append a numeric suffix so multiple books can share a language
		for i := 2; ; i++ {
			candidate := fmt.Sprintf("%s-exercises-%d", bookPlan.Language, i)
			if _, taken := bookRegistry[candidate]; !taken {
				slug = candidate
				break
			}
		}
	}
	bookRegistryMu.RUnlock()

	bookDir := filepath.Join("books", slug)
	os.MkdirAll(filepath.Join(bookDir, "data", "chapters"), 0755)
	os.MkdirAll(filepath.Join(bookDir, "data", "solutions"), 0755)

	// Use user-provided title/icon or AI-generated ones
	title := req.Title
	if title == "" {
		title = bookPlan.Title
	}
	if title == "" {
		title = bookPlan.LanguageDisplayName + " Exercises"
	}
	icon := req.Icon
	if icon == "" {
		icon = bookPlan.Icon
	}
	if icon == "" {
		icon = "📖"
	}

	cfg := Config{
		Language:            bookPlan.Language,
		LanguageDisplayName: bookPlan.LanguageDisplayName,
		FileExtension:       bookPlan.FileExtension,
		MonacoLanguageID:    bookPlan.MonacoLanguageID,
		RunCommand:          bookPlan.RunCommand,
		StarterTemplate:     bookPlan.StarterTemplate,
		Port:                0,
	}
	cfgJSON, _ := json.MarshalIndent(cfg, "", "  ")
	os.WriteFile(filepath.Join(bookDir, "config.json"), cfgJSON, 0644)

	meta := BookMeta{
		Slug:                slug,
		Title:               title,
		Description:         req.Description,
		Language:            bookPlan.Language,
		LanguageDisplayName: bookPlan.LanguageDisplayName,
		Icon:                icon,
		CreatedAt:           time.Now().Format(time.RFC3339),
		UpdatedAt:           time.Now().Format(time.RFC3339),
	}
	metaJSON, _ := json.MarshalIndent(meta, "", "  ")
	os.WriteFile(filepath.Join(bookDir, "book.json"), metaJSON, 0644)

	sendEvent(map[string]interface{}{"stage": "Loading book...", "progress": 40})

	book, err := loadBook(slug)
	if err != nil {
		sendEvent(map[string]interface{}{"stage": "Failed to load book", "progress": 100, "error": err.Error()})
		return
	}
	bookRegistryMu.Lock()
	bookRegistry[slug] = book
	bookRegistryMu.Unlock()

	// Generate the first chapter
	if bookPlan.FirstChapterTopic != "" {
		diff := bookPlan.FirstChapterDiff
		if diff == "" {
			diff = "beginner"
		}
		sendEvent(map[string]interface{}{"stage": "Generating first chapter...", "progress": 50})
		_, err := generateChapter(book, bookPlan.FirstChapterTopic, diff, 1)
		if err != nil {
			log.Printf("Failed to generate initial chapter for %s: %v", slug, err)
			sendEvent(map[string]interface{}{"stage": "Book created (chapter generation failed)", "progress": 100, "slug": slug, "book": true})
			return
		}
		sendEvent(map[string]interface{}{"stage": "First chapter ready!", "progress": 90})
	}

	sendEvent(map[string]interface{}{"stage": "Done!", "progress": 100, "slug": slug, "book": true})
}

func handleDeleteBook(w http.ResponseWriter, r *http.Request) {
	book, err := getBook(r)
	if err != nil {
		jsonError(w, err.Error(), http.StatusNotFound)
		return
	}

	// Close DB before removing
	if book.DB != nil {
		book.DB.Close()
	}

	bookRegistryMu.Lock()
	delete(bookRegistry, book.Slug)
	bookRegistryMu.Unlock()

	if err := os.RemoveAll(book.Dir); err != nil {
		jsonError(w, "Failed to delete book directory: "+err.Error(), http.StatusInternalServerError)
		return
	}

	jsonResponse(w, map[string]string{"status": "deleted"}, http.StatusOK)
}

// ─── Main ───────────────────────────────────────────────────────────────────

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start).Round(time.Millisecond))
	})
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func main() {
	os.MkdirAll("books", 0755)
	os.MkdirAll("static", 0755)
	loadDotEnv()
	if os.Getenv("CEREBRAS_API_KEY") != "" {
		log.Printf("Cerebras API key loaded — analysis will use Cerebras (gpt-oss-120b)")
	}
	migrateFromFlatStructure()
	loadAllBooks()
	startAnalysisWorker()

	mux := http.NewServeMux()

	// Book management routes
	mux.HandleFunc("GET /api/books", handleListBooks)
	mux.HandleFunc("GET /api/books/{bookSlug}", handleGetBookInfo)
	mux.HandleFunc("POST /api/books", handleCreateBook)
	mux.HandleFunc("DELETE /api/books/{bookSlug}", handleDeleteBook)

	// Per-book API routes
	mux.HandleFunc("GET /api/books/{bookSlug}/config", handleConfig)
	mux.HandleFunc("GET /api/books/{bookSlug}/chapters", handleListChapters)
	mux.HandleFunc("GET /api/books/{bookSlug}/chapters/{slug}", handleGetChapter)
	mux.HandleFunc("POST /api/books/{bookSlug}/chapters/generate", handleGenerateChapter)
	mux.HandleFunc("POST /api/books/{bookSlug}/chapters/generate-stream", handleGenerateChapterStream)
	mux.HandleFunc("GET /api/books/{bookSlug}/solutions/{chapter}/{exercise}", handleGetSolution)
	mux.HandleFunc("PUT /api/books/{bookSlug}/solutions/{chapter}/{exercise}", handlePutSolution)
	mux.HandleFunc("POST /api/books/{bookSlug}/run", handleRun)
	mux.HandleFunc("POST /api/books/{bookSlug}/chat", handleChat)
	mux.HandleFunc("GET /api/books/{bookSlug}/annotations/{chapter}/{exercise}", handleGetAnnotations)
	mux.HandleFunc("POST /api/books/{bookSlug}/conversations", handleSaveConversation)
	mux.HandleFunc("GET /api/books/{bookSlug}/conversations", handleGetConversations)
	mux.HandleFunc("GET /api/books/{bookSlug}/progress", handleGetProgress)
	mux.HandleFunc("PUT /api/books/{bookSlug}/progress/{chapter}/{exercise}", handleUpdateProgress)

	// Per-book profile API routes
	mux.HandleFunc("GET /api/books/{bookSlug}/profile/skills", handleProfileSkills)
	mux.HandleFunc("GET /api/books/{bookSlug}/profile/errors", handleProfileErrors)
	mux.HandleFunc("GET /api/books/{bookSlug}/profile/errors/{chapter}/{exercise}", handleProfileErrorsForExercise)
	mux.HandleFunc("GET /api/books/{bookSlug}/profile/insights", handleProfileInsights)
	mux.HandleFunc("GET /api/books/{bookSlug}/profile/insights/{chapter}/{exercise}", handleProfileInsightsForExercise)
	mux.HandleFunc("GET /api/books/{bookSlug}/profile/todos", handleProfileTodos)
	mux.HandleFunc("PUT /api/books/{bookSlug}/profile/todos/{id}", handleProfileUpdateTodo)
	mux.HandleFunc("GET /api/books/{bookSlug}/profile/suggestions", handleProfileSuggestions)
	mux.HandleFunc("POST /api/books/{bookSlug}/profile/suggestions/{id}/generate", handleProfileGenerateSuggestion)
	mux.HandleFunc("GET /api/books/{bookSlug}/profile/summary", handleProfileSummary)
	mux.HandleFunc("GET /api/books/{bookSlug}/profile/timeline", handleProfileTimeline)
	mux.HandleFunc("GET /api/books/{bookSlug}/profile/skill-history", handleProfileSkillHistory)
	mux.HandleFunc("GET /api/books/{bookSlug}/debug/context", handleDebugContext)
	mux.HandleFunc("GET /api/books/{bookSlug}/debug/run-check", handleDebugRunCheck)

	// Static files — no-cache for HTML to ensure latest JS is served
	staticFS := http.FileServer(http.Dir("static"))
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
		http.ServeFile(w, r, "static/home.html")
	})
	// Explicit handler for index.html (http.ServeFile redirects /index.html -> /, so use ServeContent)
	mux.HandleFunc("GET /index.html", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
		f, err := os.Open("static/index.html")
		if err != nil {
			http.NotFound(w, r)
			return
		}
		defer f.Close()
		fi, _ := f.Stat()
		http.ServeContent(w, r, "index.html", fi.ModTime(), f)
	})
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, ".html") {
			w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
		}
		staticFS.ServeHTTP(w, r)
	})

	handler := loggingMiddleware(corsMiddleware(mux))

	port := 3000
	// Use port from first book if available, else default
	bookRegistryMu.RLock()
	for _, book := range bookRegistry {
		if book.Config.Port > 0 {
			port = book.Config.Port
			break
		}
	}
	bookRegistryMu.RUnlock()

	addr := fmt.Sprintf("127.0.0.1:%d", port)
	log.Printf("Programming Exercises IDE starting on http://%s", addr)
	log.Printf("Loaded %d book(s)", len(bookRegistry))

	if err := http.ListenAndServe(addr, handler); err != nil {
		log.Fatal(err)
	}
}

