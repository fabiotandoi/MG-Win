package main

import (
	"archive/zip"
	"crypto/rand"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
)

const version = "0.1.0"

type game struct {
	UUID     string `json:"uuid,omitempty"`
	ID       string `json:"id"`
	Title    string `json:"title"`
	System   string `json:"system"`
	ROM      string `json:"rom"`
	Core     string `json:"core"`
	Favorite bool   `json:"favorite,omitempty"`
	Producer string `json:"producer,omitempty"`
	Year     string `json:"year,omitempty"`
}

type settings struct {
	RetroArchApp         string            `json:"retroarchApp"`
	PreferLocalRetroArch bool              `json:"preferLocalRetroArch"`
	DisplayMode          string            `json:"displayMode"`
	EscapeToQuit         bool              `json:"escapeToQuit"`
	KeyboardControls     map[string]string `json:"keyboardControls"`
	CoreBySystem         map[string]string `json:"coreBySystem"`
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %s\n", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		printUsage()
		return nil
	}

	switch args[0] {
	case "version":
		fmt.Printf("mg-core %s\n", version)
		return nil
	case "list":
		return runList(args[1:])
	case "validate":
		return runValidate(args[1:])
	case "import":
		return runImport(args[1:])
	case "edit":
		return runEdit(args[1:])
	case "remove":
		return runRemove(args[1:])
	case "launch":
		return runLaunch(args[1:])
	case "help", "-h", "--help":
		printUsage()
		return nil
	default:
		return fmt.Errorf("unknown command: %s", args[0])
	}
}

func runImport(args []string) error {
	options, err := parseOptions(args)
	if err != nil {
		return err
	}

	root, err := projectRoot(options.value("root", "."))
	if err != nil {
		return err
	}

	source := options.value("rom", "")
	if source == "" {
		return errors.New("--rom is required")
	}
	source, err = filepath.Abs(source)
	if err != nil {
		return err
	}

	if err := validateSourceROM(source); err != nil {
		return err
	}

	system := strings.ToLower(strings.TrimSpace(options.value("system", "")))
	if system == "" {
		system = systemForExtension(filepath.Ext(source))
	}
	if system == "" {
		return fmt.Errorf("unsupported file extension: %s", filepath.Ext(source))
	}

	settings, err := loadSettings(root)
	if err != nil {
		return err
	}

	title := strings.TrimSpace(options.value("title", ""))
	if title == "" {
		title = titleFromFilename(source)
	}

	imageFiles := options.values("image")
	for _, imageFile := range imageFiles {
		if err := validateImage(imageFile); err != nil {
			return err
		}
	}

	romDir := filepath.Join(root, "roms", system)
	if err := os.MkdirAll(romDir, 0755); err != nil {
		return err
	}

	destination := filepath.Join(romDir, filepath.Base(source))
	if !samePath(source, destination) {
		if err := copyFile(source, destination); err != nil {
			return err
		}
	}

	games, err := loadGameMaps(root)
	if err != nil {
		return err
	}

	gameID := uniqueGameID(slugify(title), games)
	core := ""
	if settings.CoreBySystem != nil {
		core = settings.CoreBySystem[system]
	}

	romRel, err := filepath.Rel(root, destination)
	if err != nil {
		return err
	}
	romRel = filepath.ToSlash(romRel)

	romStem := strings.TrimSuffix(filepath.Base(destination), filepath.Ext(destination))
	imagesDir := filepath.Join(root, "images", romStem)
	if err := os.MkdirAll(imagesDir, 0755); err != nil {
		return err
	}

	var copiedImages []string
	for _, imageFile := range imageFiles {
		copied, err := copyWithUniqueName(imageFile, imagesDir)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, copied)
		if err != nil {
			return err
		}
		copiedImages = append(copiedImages, filepath.ToSlash(rel))
	}

	newGame := map[string]any{
		"uuid":     newUUID(),
		"id":       gameID,
		"title":    title,
		"system":   system,
		"rom":      romRel,
		"core":     core,
		"favorite": false,
	}
	if producer := strings.TrimSpace(options.value("producer", "")); producer != "" {
		newGame["producer"] = producer
	}
	if year := strings.TrimSpace(options.value("year", "")); year != "" {
		newGame["year"] = year
	}

	games = append(games, newGame)
	if err := writeGameMaps(root, games); err != nil {
		return err
	}

	fmt.Printf("Imported: %s\n", title)
	fmt.Printf("Game id: %s\n", gameID)
	fmt.Printf("ROM: %s\n", romRel)
	fmt.Printf("Images folder: %s\n", filepath.ToSlash(filepath.Join("images", romStem)))
	for _, image := range copiedImages {
		fmt.Printf("Image: %s\n", image)
	}
	if core == "" {
		fmt.Printf("Warning: no default core configured for system: %s\n", system)
	} else if !fileExists(root, core) {
		fmt.Printf("Warning: configured core is missing: %s\n", core)
	}
	return nil
}

func runEdit(args []string) error {
	options, err := parseOptions(args)
	if err != nil {
		return err
	}

	root, err := projectRoot(options.value("root", "."))
	if err != nil {
		return err
	}

	key := options.value("id", "")
	if key == "" {
		return errors.New("--id is required")
	}
	title := strings.TrimSpace(options.value("title", ""))
	if title == "" {
		return errors.New("--title is required")
	}

	games, err := loadGameMaps(root)
	if err != nil {
		return err
	}
	index, target := findGameMap(games, key)
	if index < 0 {
		return fmt.Errorf("game not found: %s", key)
	}

	romRel := stringValue(target["rom"])
	romStem := strings.TrimSuffix(filepath.Base(romRel), filepath.Ext(romRel))
	imagesDir := filepath.Join(root, "images", romStem)
	if err := os.MkdirAll(imagesDir, 0755); err != nil {
		return err
	}

	for _, relativePath := range options.values("remove-image") {
		targetPath, err := safeProjectPath(root, relativePath)
		if err != nil {
			return err
		}
		if err := removeIfExists(targetPath); err != nil {
			return err
		}
		fmt.Printf("Removed image: %s\n", filepath.ToSlash(relativePath))
	}

	for _, imageFile := range options.values("add-image") {
		if err := validateImage(imageFile); err != nil {
			return err
		}
		copied, err := copyWithUniqueName(imageFile, imagesDir)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, copied)
		if err != nil {
			return err
		}
		fmt.Printf("Added image: %s\n", filepath.ToSlash(rel))
	}

	target["title"] = title
	setOptionalString(target, "producer", options.value("producer", ""))
	setOptionalString(target, "year", options.value("year", ""))
	games[index] = target

	if err := writeGameMaps(root, games); err != nil {
		return err
	}
	fmt.Printf("Updated game: %s\n", title)
	return nil
}

func runRemove(args []string) error {
	options, err := parseOptions(args)
	if err != nil {
		return err
	}

	root, err := projectRoot(options.value("root", "."))
	if err != nil {
		return err
	}
	key := options.value("id", "")
	if key == "" {
		return errors.New("--id is required")
	}
	if !options.has("confirm") {
		return errors.New("--confirm is required")
	}

	games, err := loadGameMaps(root)
	if err != nil {
		return err
	}
	index, target := findGameMap(games, key)
	if index < 0 {
		return fmt.Errorf("game not found: %s", key)
	}

	romRel := stringValue(target["rom"])
	gameID := stringValue(target["id"])
	romStem := strings.TrimSuffix(filepath.Base(romRel), filepath.Ext(romRel))

	removeCandidates := []string{}
	if romRel != "" {
		removeCandidates = append(removeCandidates, romRel)
	}
	if gameID != "" {
		removeCandidates = append(removeCandidates, filepath.Join("images", gameID))
	}
	if romStem != "" && romStem != gameID {
		removeCandidates = append(removeCandidates, filepath.Join("images", romStem))
	}

	for _, candidate := range removeCandidates {
		path, err := safeProjectPath(root, candidate)
		if err != nil {
			return err
		}
		if err := removeIfExists(path); err != nil {
			return err
		}
		fmt.Printf("Removed: %s\n", filepath.ToSlash(candidate))
	}

	games = append(games[:index], games[index+1:]...)
	if err := writeGameMaps(root, games); err != nil {
		return err
	}
	fmt.Printf("Removed game: %s\n", stringValue(target["title"]))
	return nil
}

func runLaunch(args []string) error {
	options, err := parseOptions(args)
	if err != nil {
		return err
	}

	root, err := projectRoot(options.value("root", "."))
	if err != nil {
		return err
	}
	key := options.value("id", "")
	if key == "" {
		return errors.New("--id is required")
	}

	games, err := loadGames(root)
	if err != nil {
		return err
	}
	settings, err := loadSettings(root)
	if err != nil {
		return err
	}

	var selected *game
	for i := range games {
		if games[i].ID == key || games[i].UUID == key {
			selected = &games[i]
			break
		}
	}
	if selected == nil {
		return fmt.Errorf("game not found: %s", key)
	}
	if selected.ROM == "" {
		return fmt.Errorf("%s: game is missing a ROM path", selected.ID)
	}
	if selected.Core == "" {
		return fmt.Errorf("%s: game is missing a core path", selected.ID)
	}
	if !fileExists(root, selected.ROM) {
		return fmt.Errorf("ROM file not found: %s", selected.ROM)
	}
	if !fileExists(root, selected.Core) {
		return fmt.Errorf("core file not found: %s", selected.Core)
	}

	retroArch := findRetroArch(root, settings)
	if retroArch == "" {
		return errors.New("RetroArch was not found")
	}

	runtimeConfig, err := writeRuntimeConfig(root, settings)
	if err != nil {
		return err
	}

	romPath := filepath.Join(root, selected.ROM)
	corePath := filepath.Join(root, selected.Core)
	fmt.Printf("Launching %s...\n", selected.Title)

	command, err := retroArchCommand(retroArch, runtimeConfig, corePath, romPath)
	if err != nil {
		return err
	}
	return command.Start()
}

func runList(args []string) error {
	flags := flag.NewFlagSet("list", flag.ContinueOnError)
	flags.SetOutput(os.Stderr)
	root := flags.String("root", ".", "Project root")
	jsonOutput := flags.Bool("json", false, "Print JSON output")
	if err := flags.Parse(args); err != nil {
		return err
	}

	projectRoot, err := projectRoot(*root)
	if err != nil {
		return err
	}

	games, err := loadGames(projectRoot)
	if err != nil {
		return err
	}

	if *jsonOutput {
		return writeJSON(os.Stdout, games)
	}

	for _, game := range games {
		fmt.Printf("%s\t%s\t%s\n", game.ID, game.System, game.Title)
	}
	return nil
}

func runValidate(args []string) error {
	flags := flag.NewFlagSet("validate", flag.ContinueOnError)
	flags.SetOutput(os.Stderr)
	root := flags.String("root", ".", "Project root")
	jsonOutput := flags.Bool("json", false, "Print JSON output")
	if err := flags.Parse(args); err != nil {
		return err
	}

	projectRoot, err := projectRoot(*root)
	if err != nil {
		return err
	}

	games, err := loadGames(projectRoot)
	if err != nil {
		return err
	}
	settings, err := loadSettings(projectRoot)
	if err != nil {
		return err
	}

	seenIDs := map[string]bool{}
	var failures []string
	var checked []string
	for _, game := range games {
		if strings.TrimSpace(game.ID) == "" {
			failures = append(failures, "game with empty id")
			continue
		}
		if seenIDs[game.ID] {
			failures = append(failures, fmt.Sprintf("duplicate game id: %s", game.ID))
		}
		seenIDs[game.ID] = true

		if strings.TrimSpace(game.Title) == "" {
			failures = append(failures, fmt.Sprintf("%s: title is empty", game.ID))
		}
		if strings.TrimSpace(game.System) == "" {
			failures = append(failures, fmt.Sprintf("%s: system is empty", game.ID))
		}
		if game.ROM == "" || !fileExists(projectRoot, game.ROM) {
			failures = append(failures, fmt.Sprintf("%s: ROM file not found: %s", game.ID, game.ROM))
		}
		if game.Core == "" || !fileExists(projectRoot, game.Core) {
			failures = append(failures, fmt.Sprintf("%s: core file not found: %s", game.ID, game.Core))
		}
		checked = append(checked, game.ID)
	}

	retroArchPath := findRetroArch(projectRoot, settings)
	if retroArchPath == "" {
		failures = append(failures, "RetroArch was not found")
	}

	if *jsonOutput {
		result := map[string]any{
			"ok":        len(failures) == 0,
			"root":      projectRoot,
			"games":     len(games),
			"checked":   checked,
			"retroarch": retroArchPath,
			"errors":    failures,
		}
		if err := writeJSON(os.Stdout, result); err != nil {
			return err
		}
		if len(failures) > 0 {
			return errors.New("validation failed")
		}
		return nil
	}

	fmt.Println("MonkeeGames core validation")
	fmt.Printf("Project root: %s\n", projectRoot)
	fmt.Printf("Platform: %s/%s\n", runtime.GOOS, runtime.GOARCH)
	fmt.Printf("Games found: %d\n", len(games))
	for _, gameID := range checked {
		fmt.Printf("Checked: %s\n", gameID)
	}
	if retroArchPath != "" {
		fmt.Printf("RetroArch found: %s\n", retroArchPath)
	}
	if len(failures) > 0 {
		for _, failure := range failures {
			fmt.Fprintf(os.Stderr, "Validation error: %s\n", failure)
		}
		return errors.New("validation failed")
	}

	fmt.Println("Validation completed successfully.")
	return nil
}

func loadGames(root string) ([]game, error) {
	if err := ensureGamesFile(root); err != nil {
		return nil, err
	}
	path := filepath.Join(root, "config", "games.json")
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("could not read config/games.json: %w", err)
	}

	var games []game
	if err := json.Unmarshal(data, &games); err != nil {
		return nil, fmt.Errorf("could not parse config/games.json: %w", err)
	}
	return games, nil
}

func loadSettings(root string) (settings, error) {
	path := filepath.Join(root, "config", "settings.json")
	data, err := os.ReadFile(path)
	if err != nil {
		return settings{}, fmt.Errorf("could not read config/settings.json: %w", err)
	}

	var result settings
	if err := json.Unmarshal(data, &result); err != nil {
		return settings{}, fmt.Errorf("could not parse config/settings.json: %w", err)
	}
	return result, nil
}

func fileExists(root, relativePath string) bool {
	path := filepath.Join(root, filepath.Clean(relativePath))
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func appExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func executableExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir() && info.Mode().Perm()&0111 != 0
}

func regularFileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func findRetroArch(root string, settings settings) string {
	if settings.RetroArchApp != "" {
		if filepath.IsAbs(settings.RetroArchApp) && retroArchExists(settings.RetroArchApp) {
			return settings.RetroArchApp
		}
		candidate := filepath.Join(root, settings.RetroArchApp)
		if retroArchExists(candidate) {
			return candidate
		}
	}

	candidates := retroArchCandidates(root)
	for _, candidate := range candidates {
		if retroArchExists(candidate) {
			return candidate
		}
	}
	return ""
}

func retroArchCandidates(root string) []string {
	switch runtime.GOOS {
	case "darwin":
		return []string{
			filepath.Join(root, "RetroArch.app"),
			filepath.Join(root, "tools", "RetroArch.app"),
			"/Applications/RetroArch.app",
		}
	case "windows":
		return []string{
			filepath.Join(root, "tools", "RetroArch", "retroarch.exe"),
			filepath.Join(root, "tools", "RetroArch", "RetroArch-Win64", "retroarch.exe"),
			filepath.Join(root, "tools", "RetroArch-Win64", "retroarch.exe"),
			filepath.Join(root, "retroarch.exe"),
			"retroarch.exe",
		}
	default:
		return []string{
			filepath.Join(root, "tools", "retroarch", "retroarch"),
			filepath.Join(root, "tools", "RetroArch-Linux", "retroarch"),
			filepath.Join(root, "retroarch"),
			"retroarch",
		}
	}
}

func retroArchExists(path string) bool {
	if runtime.GOOS == "darwin" && strings.HasSuffix(path, ".app") {
		return appExists(path)
	}
	if filepath.Base(path) == path {
		_, err := exec.LookPath(path)
		return err == nil
	}
	if runtime.GOOS == "windows" {
		return regularFileExists(path)
	}
	return executableExists(path)
}

func retroArchCommand(retroArch, runtimeConfig, corePath, romPath string) (*exec.Cmd, error) {
	args := []string{"--appendconfig", runtimeConfig, "-L", corePath, romPath}
	if runtime.GOOS == "darwin" && strings.HasSuffix(retroArch, ".app") {
		openArgs := append([]string{retroArch, "--args"}, args...)
		return exec.Command("open", openArgs...), nil
	}
	return exec.Command(retroArch, args...), nil
}

type parsedOptions struct {
	items map[string][]string
}

func parseOptions(args []string) (parsedOptions, error) {
	result := parsedOptions{items: map[string][]string{}}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if !strings.HasPrefix(arg, "--") {
			return result, fmt.Errorf("unexpected argument: %s", arg)
		}
		key := strings.TrimPrefix(arg, "--")
		if key == "" {
			return result, errors.New("empty option name")
		}
		if key == "confirm" {
			result.items[key] = append(result.items[key], "true")
			continue
		}
		if i+1 >= len(args) || strings.HasPrefix(args[i+1], "--") {
			return result, fmt.Errorf("--%s requires a value", key)
		}
		result.items[key] = append(result.items[key], args[i+1])
		i++
	}
	return result, nil
}

func (options parsedOptions) value(key, fallback string) string {
	values := options.items[key]
	if len(values) == 0 {
		return fallback
	}
	return values[len(values)-1]
}

func (options parsedOptions) values(key string) []string {
	return append([]string(nil), options.items[key]...)
}

func (options parsedOptions) has(key string) bool {
	_, ok := options.items[key]
	return ok
}

func projectRoot(value string) (string, error) {
	root, err := filepath.Abs(value)
	if err != nil {
		return "", err
	}
	if isProjectRoot(root) {
		return root, nil
	}
	if detected, ok := detectProjectRoot(root); ok {
		return detected, nil
	}
	if executablePath, err := os.Executable(); err == nil {
		if detected, ok := detectProjectRoot(filepath.Dir(executablePath)); ok {
			return detected, nil
		}
	}
	return "", fmt.Errorf("project root not found from: %s", root)
}

func detectProjectRoot(start string) (string, bool) {
	current, err := filepath.Abs(start)
	if err != nil {
		return "", false
	}
	for {
		if isProjectRoot(current) {
			return current, true
		}
		parent := filepath.Dir(current)
		if parent == current {
			return "", false
		}
		current = parent
	}
}

func isProjectRoot(path string) bool {
	if info, err := os.Stat(filepath.Join(path, "config", "settings.json")); err != nil || info.IsDir() {
		return false
	}
	if info, err := os.Stat(filepath.Join(path, "config", "games.json")); err == nil && !info.IsDir() {
		return true
	}
	if info, err := os.Stat(filepath.Join(path, "config", "games.example.json")); err == nil && !info.IsDir() {
		return true
	}
	return false
}

func ensureGamesFile(root string) error {
	gamesPath := filepath.Join(root, "config", "games.json")
	if info, err := os.Stat(gamesPath); err == nil && !info.IsDir() {
		return nil
	}

	examplePath := filepath.Join(root, "config", "games.example.json")
	data := []byte("[]\n")
	if exampleData, err := os.ReadFile(examplePath); err == nil {
		data = exampleData
	}
	if err := os.MkdirAll(filepath.Dir(gamesPath), 0755); err != nil {
		return err
	}
	if err := os.WriteFile(gamesPath, data, 0644); err != nil {
		return fmt.Errorf("could not create config/games.json: %w", err)
	}
	return nil
}

func loadGameMaps(root string) ([]map[string]any, error) {
	if err := ensureGamesFile(root); err != nil {
		return nil, err
	}
	path := filepath.Join(root, "config", "games.json")
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("could not read config/games.json: %w", err)
	}

	var games []map[string]any
	if err := json.Unmarshal(data, &games); err != nil {
		return nil, fmt.Errorf("could not parse config/games.json: %w", err)
	}
	return games, nil
}

func writeGameMaps(root string, games []map[string]any) error {
	path := filepath.Join(root, "config", "games.json")
	data, err := json.MarshalIndent(games, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(path, data, 0644)
}

func writeJSON(writer io.Writer, value any) error {
	encoder := json.NewEncoder(writer)
	encoder.SetIndent("", "  ")
	return encoder.Encode(value)
}

func findGameMap(games []map[string]any, key string) (int, map[string]any) {
	for index, game := range games {
		if stringValue(game["id"]) == key || stringValue(game["uuid"]) == key {
			return index, game
		}
	}
	return -1, nil
}

func stringValue(value any) string {
	if text, ok := value.(string); ok {
		return text
	}
	return ""
}

func setOptionalString(target map[string]any, key, value string) {
	value = strings.TrimSpace(value)
	if value == "" {
		delete(target, key)
		return
	}
	target[key] = value
}

func systemForExtension(extension string) string {
	switch strings.ToLower(extension) {
	case ".nes", ".fds":
		return "nes"
	case ".md", ".gen", ".smd":
		return "megadrive"
	case ".sms":
		return "mastersystem"
	case ".zip", ".7z":
		return "arcade"
	default:
		return ""
	}
}

func validateSourceROM(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("file not found: %s", path)
	}
	if info.IsDir() {
		return fmt.Errorf("not a file: %s", path)
	}
	if info.Size() == 0 {
		return errors.New("file is empty")
	}

	extension := strings.ToLower(filepath.Ext(path))
	switch extension {
	case ".zip":
		reader, err := zip.OpenReader(path)
		if err != nil {
			return errors.New("zip archive is invalid or corrupted")
		}
		defer reader.Close()
		for _, file := range reader.File {
			handle, err := file.Open()
			if err != nil {
				return fmt.Errorf("zip archive appears corrupted at entry: %s", file.Name)
			}
			_, copyErr := io.Copy(io.Discard, handle)
			closeErr := handle.Close()
			if copyErr != nil || closeErr != nil {
				return fmt.Errorf("zip archive appears corrupted at entry: %s", file.Name)
			}
		}
	case ".7z":
		fmt.Println("Warning: 7z integrity check is not available without extra tools; file will be copied as-is.")
	case ".nes":
		data := make([]byte, 4)
		handle, err := os.Open(path)
		if err != nil {
			return err
		}
		_, readErr := io.ReadFull(handle, data)
		closeErr := handle.Close()
		if readErr != nil || closeErr != nil || string(data) != "NES\x1a" {
			return errors.New("NES file has an invalid iNES header")
		}
	default:
		if systemForExtension(extension) == "" {
			return fmt.Errorf("unsupported file extension: %s", extension)
		}
	}
	return nil
}

func validateImage(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("image file not found: %s", path)
	}
	if info.IsDir() {
		return fmt.Errorf("image path is a folder: %s", path)
	}
	if info.Size() == 0 {
		return fmt.Errorf("image file is empty: %s", path)
	}

	switch strings.ToLower(filepath.Ext(path)) {
	case ".png", ".jpg", ".jpeg", ".webp", ".gif", ".tiff", ".tif", ".bmp", ".heic", ".avif":
		return nil
	default:
		return fmt.Errorf("unsupported image extension: %s", path)
	}
}

func titleFromFilename(path string) string {
	stem := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	stem = strings.ReplaceAll(stem, "-", " ")
	stem = strings.ReplaceAll(stem, "_", " ")
	return strings.Title(stem)
}

func slugify(value string) string {
	value = strings.ToLower(value)
	pattern := regexp.MustCompile(`[^a-z0-9]+`)
	value = pattern.ReplaceAllString(value, "-")
	value = strings.Trim(value, "-")
	if value == "" {
		return "game"
	}
	return value
}

func uniqueGameID(base string, games []map[string]any) string {
	existing := map[string]bool{}
	for _, game := range games {
		existing[stringValue(game["id"])] = true
	}
	id := base
	counter := 2
	for existing[id] {
		id = fmt.Sprintf("%s-%d", base, counter)
		counter++
	}
	return id
}

func newUUID() string {
	var data [16]byte
	if _, err := rand.Read(data[:]); err != nil {
		return ""
	}
	data[6] = (data[6] & 0x0f) | 0x40
	data[8] = (data[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x", data[0:4], data[4:6], data[6:8], data[8:10], data[10:16])
}

func samePath(a, b string) bool {
	absA, errA := filepath.Abs(a)
	absB, errB := filepath.Abs(b)
	return errA == nil && errB == nil && absA == absB
}

func copyFile(source, destination string) error {
	input, err := os.Open(source)
	if err != nil {
		return err
	}
	defer input.Close()

	output, err := os.Create(destination)
	if err != nil {
		return err
	}
	if _, err := io.Copy(output, input); err != nil {
		output.Close()
		return err
	}
	return output.Close()
}

func copyWithUniqueName(source, destinationDir string) (string, error) {
	source, err := filepath.Abs(source)
	if err != nil {
		return "", err
	}
	stem := strings.TrimSuffix(filepath.Base(source), filepath.Ext(source))
	extension := filepath.Ext(source)
	destination := filepath.Join(destinationDir, filepath.Base(source))
	counter := 2
	for {
		if _, err := os.Stat(destination); os.IsNotExist(err) {
			break
		}
		destination = filepath.Join(destinationDir, fmt.Sprintf("%s-%d%s", stem, counter, extension))
		counter++
	}
	if err := copyFile(source, destination); err != nil {
		return "", err
	}
	return destination, nil
}

func safeProjectPath(root, relativePath string) (string, error) {
	target := filepath.Join(root, filepath.Clean(relativePath))
	target, err := filepath.Abs(target)
	if err != nil {
		return "", err
	}
	if target != root && !strings.HasPrefix(target, root+string(os.PathSeparator)) {
		return "", fmt.Errorf("refusing path outside project: %s", relativePath)
	}
	return target, nil
}

func removeIfExists(path string) error {
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if info.IsDir() {
		return os.RemoveAll(path)
	}
	return os.Remove(path)
}

func writeRuntimeConfig(root string, settings settings) (string, error) {
	runtimeDir := filepath.Join(root, "runtime")
	if err := os.MkdirAll(runtimeDir, 0755); err != nil {
		return "", err
	}
	runtimeConfig := filepath.Join(runtimeDir, "retroarch-launch.cfg")

	fullscreen := "false"
	if strings.EqualFold(strings.TrimSpace(settings.DisplayMode), "fullscreen") {
		fullscreen = "true"
	}
	exitKey := "escape"
	if !settings.EscapeToQuit {
		exitKey = "nul"
	}
	keyboard := settings.KeyboardControls
	key := func(name, fallback string) string {
		if keyboard == nil {
			return fallback
		}
		value := strings.TrimSpace(keyboard[name])
		if value == "" {
			return fallback
		}
		return value
	}

	lines := []string{
		fmt.Sprintf(`video_fullscreen = "%s"`, fullscreen),
		`pause_nonactive = "false"`,
		fmt.Sprintf(`input_exit_emulator = "%s"`, exitKey),
		`input_driver = "cocoa"`,
		`input_enable_hotkey = "nul"`,
		`input_menu_toggle = "f1"`,
		`input_player1_joypad_index = "0"`,
		`input_player1_analog_dpad_mode = "1"`,
		fmt.Sprintf(`input_player1_up = "%s"`, key("up", "up")),
		fmt.Sprintf(`input_player1_down = "%s"`, key("down", "down")),
		fmt.Sprintf(`input_player1_left = "%s"`, key("left", "left")),
		fmt.Sprintf(`input_player1_right = "%s"`, key("right", "right")),
		fmt.Sprintf(`input_player1_select = "%s"`, key("coin", "rshift")),
		fmt.Sprintf(`input_player1_start = "%s"`, key("start", "enter")),
		fmt.Sprintf(`input_player1_b = "%s"`, key("button1", "z")),
		fmt.Sprintf(`input_player1_a = "%s"`, key("button2", "x")),
		fmt.Sprintf(`input_player1_y = "%s"`, key("button3", "a")),
		fmt.Sprintf(`input_player1_x = "%s"`, key("button4", "s")),
		fmt.Sprintf(`input_player1_l = "%s"`, key("button5", "q")),
		fmt.Sprintf(`input_player1_r = "%s"`, key("button6", "w")),
		fmt.Sprintf(`savefile_directory = "%s"`, filepath.Join(root, "saves")),
		fmt.Sprintf(`savestate_directory = "%s"`, filepath.Join(root, "states")),
		fmt.Sprintf(`system_directory = "%s"`, filepath.Join(root, "bios")),
		fmt.Sprintf(`cheat_database_path = "%s"`, filepath.Join(root, "cheats")),
		`menu_show_advanced_settings = "true"`,
		`quick_menu_show_options = "true"`,
		`quick_menu_show_cheats = "true"`,
		`quick_menu_show_controls = "true"`,
		`quick_menu_show_save_game_overrides = "true"`,
	}

	if err := os.WriteFile(runtimeConfig, []byte(strings.Join(lines, "\n")+"\n"), 0644); err != nil {
		return "", err
	}
	return runtimeConfig, nil
}

func printUsage() {
	fmt.Println("Usage:")
	fmt.Println("  mg-core version")
	fmt.Println("  mg-core list [--root <project-root>] [--json]")
	fmt.Println("  mg-core validate [--root <project-root>] [--json]")
	fmt.Println("  mg-core import --rom <file> [--system <system>] [--title <title>] [--producer <name>] [--year <year>] [--image <file>]...")
	fmt.Println("  mg-core edit --id <game-id-or-uuid> --title <title> [--producer <name>] [--year <year>] [--add-image <file>]... [--remove-image <relative-path>]...")
	fmt.Println("  mg-core remove --id <game-id-or-uuid> --confirm")
	fmt.Println("  mg-core launch --id <game-id-or-uuid>")
}
