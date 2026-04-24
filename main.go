package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/fatih/color"
)

func main() {

	// os.Args[0] is the name of the executable
	if len(os.Args) < 2 {
		showHelp()
		os.Exit(1)
	}

	command := os.Args[1]
	params := os.Args[2:] // everything after the command, could be empty

	switch command {
	case "help":
		showHelp()
		os.Exit(0)
	case "add":
		handleAdd(params)
	case "list":
		handleList(params)
	case "delete":
		handleDelete(params)
	case "mark-in-progress":
		handleMarkInProgress(params)
	case "mark-done":
		handleMarkDone(params)
	case "update":
		handleUpdate(params)
	case "search":
		handleSearch(params)
	case "export":
		handleExport(params)
	case "import":
		handleImport(params)
	default:
		printErrorMsg(fmt.Sprintf("Unknown command: %s", command))
		showHelp()
		os.Exit(1)
	}
}

func showHelp() {
	bold := color.New(color.Bold).SprintFunc()
	cmd := color.New(color.FgCyan, color.Bold).SprintFunc()
	flag := color.New(color.FgYellow).SprintFunc()
	section := color.New(color.FgHiMagenta, color.Bold).SprintFunc()
	desc := color.New(color.FgHiBlack).SprintFunc()

	fmt.Println()
	fmt.Println(bold("CmiSee — Your personal task manager"))
	fmt.Println()

	fmt.Println(bold("Usage:"))
	fmt.Println("  go run . <command> [arguments]")
	fmt.Println()

	// COMMANDS
	fmt.Println(section("Commands"))
	fmt.Println()

	fmt.Printf("  %-20s %s\n",
		cmd("add"),
		"\"description\" "+flag("[--priority]")+" "+flag("[--due]"),
	)
	fmt.Println("  " + desc("Add a new task"))
	fmt.Println()

	fmt.Printf("  %-20s %s\n",
		cmd("list"),
		"[status] "+flag("[--sort]")+" "+flag("[--overdue]"),
	)
	fmt.Println("  " + desc("List tasks (filter, sort, overdue)"))
	fmt.Println("  " + desc("status: done | todo | in-progress"))
	fmt.Println()

	fmt.Printf("  %-20s %s\n",
		cmd("update"),
		"<id> "+flag("[--desc]")+" "+flag("[--status]")+" "+flag("[--priority]"),
	)
	fmt.Println("  " + desc("Update task fields"))
	fmt.Println()

	fmt.Printf("  %-20s %s\n", cmd("delete"), "<id> [id...]")
	fmt.Println("  " + desc("Delete one or more tasks"))
	fmt.Println()

	fmt.Printf("  %-20s %s\n", cmd("mark-in-progress"), "<id> [id...]")
	fmt.Println("  " + desc("Mark task(s) as in-progress"))
	fmt.Println()

	fmt.Printf("  %-20s %s\n", cmd("mark-done"), "<id> [id...]")
	fmt.Println("  " + desc("Mark task(s) as done"))
	fmt.Println()

	fmt.Printf("  %-20s %s\n", cmd("search"), "\"query\"")
	fmt.Println("  " + desc("Search tasks by description"))
	fmt.Println()

	fmt.Printf("  %-20s %s\n", cmd("export"), "<filename>")
	fmt.Println("  " + desc("Export tasks to JSON"))
	fmt.Println()

	fmt.Printf("  %-20s %s\n",
		cmd("import"),
		"<filename> "+flag("[--merge]")+" "+flag("[--dedupe]"),
	)
	fmt.Println("  " + desc("Import tasks from JSON"))
	fmt.Println()

	// FLAGS
	fmt.Println(section("⚙ Flags"))
	fmt.Println()

	fmt.Printf("  %-15s %s\n", flag("--priority"), "high | medium | low")
	fmt.Printf("  %-15s %s\n", flag("--status"), "todo | in-progress | done")
	fmt.Printf("  %-15s %s\n", flag("--due"), "YYYY-MM-DD")
	fmt.Printf("  %-15s %s\n", flag("--sort"), "priority")
	fmt.Printf("  %-15s %s\n", flag("--overdue"), "Show overdue tasks only")
	fmt.Printf("  %-15s %s\n", flag("--merge"), "Merge imported tasks")
	fmt.Printf("  %-15s %s\n", flag("--dedupe"), "Skip duplicates")

	fmt.Println()
	fmt.Println(color.New(color.FgHiBlack).Sprint("Tip: Combine filters like `list done --overdue --sort priority`"))
	fmt.Println()
}

func handleAdd(params []string) {
	if len(params) < 1 {
		fmt.Println("Usage: task-cli add \"description\" [--priority high|medium|low]")
		return
	}

	priority := ""
	due := ""

	// parse flags
	for i := 0; i < len(params); i++ {
		if params[i] == "--priority" && i+1 < len(params) {
			priority = params[i+1]
		}
		if params[i] == "--due" && i+1 < len(params) {
			due = params[i+1]
		}
	}

	// validate due date
	if due != "" {
		_, err := time.Parse("2006-01-02", due)
		if err != nil {
			fmt.Println("Invalid due date format. Use: YYYY-MM-DD")
			return
		}
	}

	// validate priority
	switch priority {
	case "", HighPriority, MediumPriority, LowPriority:
		// proceed
	default:
		fmt.Printf("Unknown priority: %q (use: high | medium | low)\n", priority)
		return
	}

	// load existing tasks
	tasks, err := getTasks()
	if err != nil {
		printError("Error loading tasks", err)
		return
	}

	// generate ID and add new task
	id := nextID(tasks)
	task := newTask(id, params[0], priority, due)

	// append to slice
	tasks = append(tasks, task)

	// save to disk
	if err := saveTasks(tasks); err != nil {
		printError("Error saving tasks", err)
		return
	}

	fmt.Println(color.New(color.FgGreen).Sprintf("✔ Task added (ID: %d)", task.ID))
}

func handleList(params []string) {
	tasks, err := getTasks()
	if err != nil {
		printError("Error loading tasks", err)
		return
	}

	// parse flags
	showOverdue := false
	sortBy := ""
	for i := 0; i < len(params); i++ {
		if params[i] == "--sort" && i+1 < len(params) {
			sortBy = params[i+1]
		}
		if params[i] == "--overdue" {
			showOverdue = true
		}
	}

	// Validate filter
	filter := ""
	for _, p := range params {
		if p == StatusDone || p == StatusTodo || p == StatusInProgress {
			filter = p
			break
		}
	}

	// sorting
	if sortBy == "priority" {
		sort.Slice(tasks, func(i, j int) bool {
			return priorityWeight(tasks[i].Priority) > priorityWeight(tasks[j].Priority)
		})
	}

	count := 0

	for _, task := range tasks {

		// Apply status filter
		if filter != "" && task.Status != filter {
			continue
		}

		// Overdue filtering logic
		overdue := isOverdue(task)

		if showOverdue && !overdue {
			continue
		}

		// Format dates
		created := task.CreatedAt
		if len(created) >= 10 {
			created = created[:10]
		}

		due := "-"
		if task.DueDate != "" {
			due = task.DueDate
		}

		// Red highlight
		prefix := ""
		if overdue {
			prefix = color.New(color.FgRed, color.Bold).Sprint("⚠ OVERDUE ")
		}

		fmt.Printf("%s%s [%-2d] %-25s (%-11s) [%s] due: %-10s %s\n",
			prefix,
			coloredStatus(task.Status),
			task.ID,
			task.Description,
			coloredStatusText(task.Status),
			coloredPriority(task.Priority),
			due,
			created,
		)

		count++
	}

	if count == 0 {
		if showOverdue {
			fmt.Println("No overdue tasks")
		} else if filter != "" {
			fmt.Printf("No tasks found with status: %s\n", filter)
		} else {
			fmt.Println(color.New(color.FgHiBlack).Sprint("No tasks found."))
		}
	}
}

func handleUpdate(params []string) {
	if len(params) < 1 {
		fmt.Println("Usage: task-cli update <id> [--desc \"text\"] [--status status] [--priority priority]")
		return
	}

	// convert string to int
	id, err := parseID(params[0])
	if err != nil {
		printErrorMsg(err.Error())
		return
	}

	// parse flags
	var desc, status, priority string

	for i := 1; i < len(params); i++ {
		switch params[i] {
		case "--desc":
			if i+1 >= len(params) {
				fmt.Println("Missing value for --desc")
				return
			}
			desc = params[i+1]
			i++

		case "--status":
			if i+1 >= len(params) {
				fmt.Println("Missing value for --status")
				return
			}
			status = params[i+1]
			i++

		case "--priority":
			if i+1 >= len(params) {
				fmt.Println("Missing value for --priority")
				return
			}
			priority = params[i+1]
			i++

		default:
			fmt.Printf("Unknown flag: %s (use: --desc, --status, --priority)\n", params[i])
			return
		}
	}

	// validate inputs
	if status != "" && status != StatusTodo && status != StatusInProgress && status != StatusDone {
		fmt.Println("Invalid status. Use: todo | in-progress | done")
		return
	}

	if priority != "" && priority != HighPriority && priority != MediumPriority && priority != LowPriority {
		fmt.Println("Invalid priority. Use: high | medium | low")
		return
	}

	if desc == "" && status == "" && priority == "" {
		fmt.Println("No fields provided to update")
		return
	}

	// load tasks
	tasks, err := getTasks()
	if err != nil {
		printError("Error loading tasks", err)
		return
	}

	// find task to update
	found := false
	for i := range tasks {
		if tasks[i].ID == id {

			if desc != "" {
				tasks[i].Description = desc
			}
			if status != "" {
				tasks[i].Status = status
			}
			if priority != "" {
				tasks[i].Priority = priority
			}

			tasks[i].UpdatedAt = time.Now().Format(time.RFC3339)
			found = true
			break
		}
	}
	if !found {
		fmt.Printf("Task with ID %d not found\n", id)
		return
	}

	if err := saveTasks(tasks); err != nil {
		printError("Error saving tasks", err)
		return
	}

	fmt.Println(color.New(color.FgGreen).Sprintf("✔ Updated task (ID: %d)", id))
}

func handleDelete(params []string) {
	if len(params) < 1 {
		fmt.Println("Usage: task-cli delete <id> [id...]")
		return
	}

	tasks, err := getTasks()
	if err != nil {
		printError("Error loading tasks", err)
		return
	}

	validIDs, skipped := parseIDs(params)

	newTasks := []Task{}
	success := 0

	for _, task := range tasks {
		if validIDs[task.ID] {
			success++
		} else {
			newTasks = append(newTasks, task)
		}
	}

	if success == 0 {
		fmt.Println("No matching tasks found.")
		if skipped > 0 {
			fmt.Printf("Skipped %d invalid or non-existent ID(s)\n", skipped)
		}
		return
	}

	if err := saveTasks(newTasks); err != nil {
		printError("Error saving tasks", err)
		return
	}

	fmt.Println(color.New(color.FgGreen).Sprintf("✔ Deleted %d task(s)", success))
	if skipped > 0 {
		fmt.Println(color.New(color.FgYellow).Sprintf("⚠ Skipped %d invalid or non-existent ID(s)", skipped))
	}
}

func handleMarkInProgress(params []string) {
	if len(params) < 1 {
		fmt.Println("Usage: task-cli mark-in-progress <id> [id...]")
		return
	}
	tasks, err := getTasks()
	if err != nil {
		printError("Error loading tasks", err)
		return
	}

	validIDs, skipped := parseIDs(params)

	success := 0

	for i := range tasks {
		if validIDs[tasks[i].ID] {
			tasks[i].Status = StatusInProgress
			tasks[i].UpdatedAt = time.Now().Format(time.RFC3339)
			success++
		}
	}

	if success == 0 {
		fmt.Println("No matching tasks found.")
		if skipped > 0 {
			fmt.Printf("Skipped %d invalid or non-existent ID(s)\n", skipped)
		}
		return
	}

	if err := saveTasks(tasks); err != nil {
		printError("Error saving tasks", err)
		return
	}

	fmt.Println(color.New(color.FgGreen).Sprintf("✔ Marked %d task(s) as in-progress", success))
	if skipped > 0 {
		fmt.Println(color.New(color.FgYellow).Sprintf("⚠ Skipped %d invalid or non-existent ID(s)", skipped))
	}
}

func handleMarkDone(params []string) {
	if len(params) < 1 {
		fmt.Println("Usage: task-cli mark-done <id> [id...]")
		return
	}
	tasks, err := getTasks()
	if err != nil {
		printError("Error loading tasks", err)
		return
	}

	validIDs, skipped := parseIDs(params)

	success := 0

	for i := range tasks {
		if validIDs[tasks[i].ID] {
			tasks[i].Status = StatusDone
			tasks[i].UpdatedAt = time.Now().Format(time.RFC3339)
			success++
		}
	}

	if success == 0 {
		fmt.Println("No matching tasks found.")
		if skipped > 0 {
			fmt.Printf("Skipped %d invalid or non-existent ID(s)\n", skipped)
		}
		return
	}

	if err := saveTasks(tasks); err != nil {
		printError("Error saving tasks", err)
		return
	}

	fmt.Println(color.New(color.FgGreen).Sprintf("✔ Marked %d task(s) as done", success))
	if skipped > 0 {
		fmt.Println(color.New(color.FgYellow).Sprintf("⚠ Skipped %d invalid or non-existent ID(s)", skipped))
	}
}

func handleSearch(params []string) {
	if len(params) < 1 {
		fmt.Println("Usage: task-cli search \"query\"")
		return
	}

	query := strings.ToLower(params[0])

	tasks, err := getTasks()
	if err != nil {
		printError("Error loading tasks", err)
		return
	}

	foundCount := 0

	for _, task := range tasks {
		if strings.Contains(strings.ToLower(task.Description), query) {

			created := task.CreatedAt
			if len(created) >= 10 {
				created = task.CreatedAt[:10]
			}

			fmt.Printf("%s [%-2d] %-25s (%-11s) [%s] due: %-10s %s\n",
				coloredStatus(task.Status),
				task.ID,
				task.Description,
				coloredStatusText(task.Status),
				coloredPriority(task.Priority),
				task.DueDate,
				created,
			)

			foundCount++
		}
	}

	if foundCount == 0 {
		fmt.Println("No matching tasks found.")
	}
}

func handleExport(params []string) {
	if len(params) < 1 {
		fmt.Println("Usage: task-cli export <filename>")
		return
	}

	filename := params[0]

	if _, err := os.Stat(filename); err == nil {
		fmt.Println(color.New(color.FgYellow).Sprint("⚠ File exists — will overwrite"))
	}

	tasks, err := getTasks()
	if err != nil {
		printError("Error loading tasks", err)
		return
	}

	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		printError("Error encoding tasks", err)
		return
	}

	if err := os.WriteFile(filename, data, 0644); err != nil {
		printError("Error writing file", err)
		return
	}

	fmt.Println(color.New(color.FgGreen).Sprintf("✔ Exported %d task(s) → %s", len(tasks), filename))

}

func handleImport(params []string) {
	if len(params) < 1 {
		fmt.Println("Usage: task-cli import <filename> [--merge] [--dedupe]")
		return
	}

	filename := params[0]

	// Parse flags
	merge := false
	dedupe := false

	for i := 1; i < len(params); i++ {
		switch params[i] {
		case "--merge":
			merge = true
		case "--dedupe":
			dedupe = true
		default:
			fmt.Printf("Unknown flag: %s\n", params[i])
			return
		}
	}

	// Read file
	data, err := os.ReadFile(filename)
	if err != nil {
		if os.IsNotExist(err) {
			printErrorMsg(fmt.Sprintf("File not found: %s", filename))
		} else {
			printError("Error reading file", err)
		}
		return
	}

	var imported []Task
	if err := json.Unmarshal(data, &imported); err != nil {
		printErrorMsg("Invalid JSON file")
		return
	}

	// basic validation
	for i := range imported {
		t := &imported[i]

		// Required field
		if t.Description == "" {
			printErrorMsg("Invalid task: missing description")
			return
		}

		// NORMALIZE missing fields
		if t.Status == "" {
			t.Status = StatusTodo
		}
		if t.Priority == "" {
			t.Priority = MediumPriority
		}

		// Validate status
		if t.Status != StatusTodo &&
			t.Status != StatusInProgress &&
			t.Status != StatusDone {
			printErrorMsg(fmt.Sprintf("Invalid status: %s", t.Status))
			return
		}

		// Validate priority
		if t.Priority != HighPriority &&
			t.Priority != MediumPriority &&
			t.Priority != LowPriority {
			printErrorMsg(fmt.Sprintf("Invalid priority: %s", t.Priority))
			return
		}

		// Validate due date
		if t.DueDate != "" {
			if _, err := time.Parse("2006-01-02", t.DueDate); err != nil {
				printErrorMsg(fmt.Sprintf("Invalid due date: %s", t.DueDate))
				return
			}
		}
	}

	// REPLACE MODE (default)
	if !merge {

		// BACKUP BEFORE REPLACING
		existing, err := getTasks()
		if err == nil && len(existing) > 0 {
			backupData, _ := json.MarshalIndent(existing, "", "  ")

			filename := "tasks_" + time.Now().Format("20060102_150405") + ".bak.json"

			_ = os.WriteFile(filename, backupData, 0644)

			fmt.Println(color.New(color.FgYellow).Sprintf("⚠ Backup created: %s", filename))
		}

		// assign fresh IDs
		for i := range imported {
			imported[i].ID = i + 1
		}

		// replace
		if err := saveTasks(imported); err != nil {
			printError("Error saving tasks", err)
			return
		}

		fmt.Println(color.New(color.FgGreen).Sprintf("✔ Imported %d task(s) (replaced existing)", len(imported)))
		return
	}

	// MERGE MODE
	existing, err := getTasks()
	if err != nil {
		printError("Error loading existing tasks", err)
		return
	}

	var finalTasks []Task
	skipped := 0

	// build dedupe map if needed
	existingMap := make(map[string]bool)
	if dedupe {
		for _, t := range existing {
			existingMap[taskKey(t)] = true
		}
	}

	// filter imported tasks
	for _, t := range imported {
		if dedupe {
			key := taskKey(t)
			if existingMap[key] {
				skipped++
				continue
			}
		}
		finalTasks = append(finalTasks, t)
	}

	seen := make(map[string]bool)
	unique := []Task{}

	for _, t := range finalTasks {
		key := taskKey(t)
		if seen[key] {
			continue
		}
		seen[key] = true
		unique = append(unique, t)
	}

	finalTasks = unique

	// assign new IDs
	next := nextID(existing)
	for i := range finalTasks {
		finalTasks[i].ID = next
		next++
	}

	// merge
	merged := append(existing, finalTasks...)

	if err := saveTasks(merged); err != nil {
		printError("Error saving tasks", err)
		return
	}

	// Output
	mode := "merged"
	if dedupe {
		mode = "merged (deduplicated)"
	}

	fmt.Println(color.New(color.FgGreen).Sprintf("✔ Imported %d task(s) (%s)", len(finalTasks), mode))

	if dedupe && skipped > 0 {
		fmt.Println(color.New(color.FgYellow).Sprintf("⚠ Skipped %d duplicate task(s)", skipped))
	}
}

// helper functions
func parseID(raw string) (int, error) {
	id, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("invalid ID %q — must be a number", raw)
	}
	return id, nil
}

func statusSymbol(status string) string {
	switch status {
	case StatusDone:
		return "✔"
	case StatusInProgress:
		return "⏳"
	case StatusTodo:
		return "•"
	default:
		return "?"
	}
}

func coloredStatus(status string) string {
	switch status {
	case StatusDone:
		return color.New(color.FgGreen).Sprint("✔")
	case StatusInProgress:
		return color.New(color.FgYellow).Sprint("⏳")
	case StatusTodo:
		return color.New(color.FgHiBlack).Sprint("•") // gray-ish
	default:
		return "?"
	}
}

func coloredStatusText(status string) string {
	switch status {
	case StatusDone:
		return color.New(color.FgGreen).Sprint(status)
	case StatusInProgress:
		return color.New(color.FgYellow).Sprint(status)
	case StatusTodo:
		return color.New(color.FgHiBlack).Sprint(status)
	default:
		return status
	}
}

func coloredPriority(p string) string {
	switch p {
	case HighPriority:
		return color.New(color.FgRed).Sprint(p)
	case MediumPriority:
		return color.New(color.FgYellow).Sprint(p)
	case LowPriority:
		return color.New(color.FgHiBlack).Sprint(p)
	default:
		return p
	}
}

func getTasks() ([]Task, error) {
	return loadTasks()
}

func priorityWeight(p string) int {
	switch p {
	case HighPriority:
		return 3
	case MediumPriority:
		return 2
	case LowPriority:
		return 1
	default:
		return 0
	}
}

func isOverdue(task Task) bool {
	if task.DueDate == "" || task.Status == StatusDone {
		return false
	}

	dueTime, err := time.Parse("2006-01-02", task.DueDate)
	if err != nil {
		return false
	}

	now := time.Now()

	// normalize both to midnight
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	due := time.Date(dueTime.Year(), dueTime.Month(), dueTime.Day(), 0, 0, 0, 0, now.Location())

	return due.Before(today)
}

func parseIDs(params []string) (map[int]bool, int) {
	valid := make(map[int]bool)
	skipped := 0

	for _, p := range params {
		id, err := parseID(p)
		if err != nil {
			skipped++
			continue
		}
		valid[id] = true
	}

	return valid, skipped
}

func taskKey(t Task) string {
	return t.Description + "|" + t.Status + "|" + t.Priority + "|" + t.DueDate
}

func printError(msg string, err error) {
	fmt.Println(color.New(color.FgRed).Sprintf("✖ %s: %v", msg, err))
}

func printErrorMsg(msg string) {
	fmt.Println(color.New(color.FgRed).Sprint("✖ " + msg))
}
