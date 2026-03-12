# Repo: `gomion`
- Path: `~/Projects/gomion`

## Module: `./cmd/color-viewer`

### Package: `color-viewer`
- Path: `./cmd/color-viewer`

## Module: `./cmd/gomion`

### Package: `cli`
- Path: `./cmd/gomion`

## Module: `./gommod`

### Package: `gommod`
- Path: `./gommod`

#### Funcs
- `AppInfo() appinfo.AppInfo`
- `Initialize(args *RunArgs) (err error)`
- `ParseConfig(cfg *gomcfg.RootConfigV1, args gompkg.ConfigArgs) (c *gompkg.Config, err error)`
- `ParseOptions(cfgOpts *gomcfg.Options, cliutilOpts *cliutil.GlobalOptions) (opts *gomion.Options, err error)`
- `Run(ctx Context, args *RunArgs) (err error)`
- `RunCLI()`

#### Types

- `CLIWriter = cliutil.Writer`

- `Context context.Context`

- `RunArgs struct{}`
  - Properties
    - `AppInfo appinfo.AppInfo`
    - `CLIArgs []string`
    - `Config cliutil.Config`
    - `Logger *slog.Logger`
    - `Options cliutil.Options`
    - `Writer cliutil.Writer`

### Package: `askai`
- Path: `./gommod/askai`

#### Vars
- `ErrAskAI = errors.New("error in Ask AI functionality")`
- `ErrEmptyResponse = errors.New("provider returned empty response")`
- `ErrProviderNotFound = errors.New("provider not found")`

#### Types

- `Agent struct{}`
  - Methods
    - `Ask(ctx context.Context, prompt string) (response string, err error)`

- `AgentArgs struct{}`
  - Properties
    - `Provider Provider`
    - `TimeoutSeconds int`

- `BaseProvider struct{}`
  - Properties
    - `MaxInputBytes int`
    - `TimeoutSeconds int`

- `ClaudeCLIProvider struct{}`
  - Properties
    - `BaseProvider`
    - `ClaudeExe dt.Filepath`
  - Methods
    - `Ask(ctx context.Context, prompt string) (response string, err error)`

- `ClaudeCLIProviderArgs struct{}`
  - Properties
    - `BaseProvider BaseProvider`
    - `ClaudeExe dt.Filepath`

- `CodexCLIProvider struct{}`
  - Properties
    - `BaseProvider`
    - `CodexExe string`
  - Methods
    - `Ask(ctx context.Context, prompt string) (response string, err error)`

- `CodexCLIProviderArgs struct{}`
  - Properties
    - `BaseProvider BaseProvider`
    - `CodexExe string`

- `Provider interface{}`
  - Methods
    - `Ask(ctx context.Context, prompt string) (response string, err error)`

### Package: `gitutils`
- Path: `./gommod/gitutils`

#### Consts
- `DefaultRemote string = "origin"`
- `DotGitPath dt.PathSegment = ".git"`
- `IgnoreFilename dt.Filename = ".gitignore"`
- `KeepFile dt.PathSegment = ".gitkeep"`

#### Vars
- `ErrAppendToGitExclude = errors.New("failed to append to .git/info/exclude")`
- `ErrAppendToGitignore = errors.New("failed to append to .gitignore")`
- `ErrBranches = errors.New("failed to list branches")`
- `ErrCommitDiff = errors.New("failed to get commit diff")`
- `ErrCommitFileDiff = errors.New("failed to get commit file diff")`
- `ErrCommitLog = errors.New("failed to get commit log")`
- `ErrCreateTag = errors.New("failed to create tag")`
- `ErrDeleteRemoteTag = errors.New("failed to delete remote tag")`
- `ErrDeleteTag = errors.New("failed to delete tag")`
- `ErrDiff = errors.New("diff error")`
- `ErrDiffStatRange = errors.New("failed to get diff stat range")`
- `ErrEmptyDiff = errors.New("empty diff error")`
- `ErrFailedInspectingGitInfoPath = errors.New("failed inspecting .git/info path")`
- `ErrFailedToGetFileSystem = errors.New("failed to get file system")`
- `ErrFailedToGetGitInfoFilepath = errors.New("failed to get .git/info filepath")`
- `ErrFailedToLoadGitInfoFile = errors.New("failed to load .git/info file")`
- `ErrFailedToLoadJSONFile = errors.New("failed to load JSON file")`
- `ErrFailedToSaveGitInfoFile = errors.New("failed to save .git/info file")`
- `ErrFailedToSaveJSONFile = errors.New("failed to save JSON file")`
- `ErrFilesChanged = errors.New("failed to get files changed")`
- `ErrGitCommandFailed = errors.New("git command failed")`
- `ErrGitInfoPathNotExist = errors.New(".git/info path does not exist")`
- `ErrInvalidGitStatusCode = errors.New("invalid git status code")`
- `ErrInvalidHunkHeader = errors.New("invalid hunk header error")`
- `ErrInvalidLineCount = errors.New("invalid line count")`
- `ErrInvalidStartPos = errors.New("invalid start position")`
- `ErrNilCachedWorktree = errors.New("cached_worktree is nil")`
- `ErrNoReachableSemverTags = errors.New("no reachable semver tags found")`
- `ErrNoSemverTags = errors.New("no semver tags found")`
- `ErrNotGitRepo = errors.New("not a git repository")`
- `ErrParseDiff = errors.New("parse diff error")`
- `ErrPushTag = errors.New("failed to push tag")`
- `ErrStageFileContent = errors.New("failed to stage file content")`
- `ErrStdErrOutput = errors.New("stderr output occurred")`
- `ErrUnstageFile = errors.New("failed to unstage file")`
- `ExcludeFilepath = dt.RelFilepathJoin(InfoPath, "exclude")`
- `InfoPath = dt.PathSegmentsJoin(DotGitPath, "info")`

#### Funcs
- `AppendToGitExclude(repoRoot dt.DirPath, patterns []string) (err error)`
- `AppendToGitignore(repoRoot dt.DirPath, patterns []string) (err error)`
- `Commit(moduleDir dt.DirPath, message string) (out string, err error)`
- `ComposeConventionalCommitSubject(typeName string, subject string) (result string)`
- `ComputeFileChecksum(content []byte) string`
- `ComputeHunkChecksum(hunk *DiffHunk) string`
- `ConventionalCommitPrefixLen(typeName string) int`
- `ConventionalCommitTypeNames() []string`
- `ExportStagedFiles(ctx context.Context, args ExportStagedArgs) (err error)`
- `FindNestedModules(moduleDir dt.DirPath) (nestedModules []string, err error)`
- `FindRepoRoot(ctx context.Context, dp dt.DirPath) (_ dt.DirPath, err error)`
- `IgnoredFiles(ctx context.Context, repoDir dt.DirPath) (files []dt.RelFilepath, err error)`
- `KeepFiles(subdirs []dt.PathSegments) (files []dt.RelFilepath)`
- `LsFilesRaw(ctx context.Context, repoDir dt.DirPath, args []string) (paths []string, err error)`
- `ParseConventionalCommitType(subject string) (typeName string, remainder string)`
- `ParseStatusFile(line string) (fp dt.RelFilepath, err error)`
- `ParseStatusFiles(output string) (files []dt.RelFilepath, err error)`
- `StageFileContent(moduleDir dt.DirPath, relPath string, content []byte) (err error)`
- `StageFiles(moduleDir dt.DirPath, paths ...string) (err error)`
- `StageModuleFiles(moduleDir dt.DirPath) (out string, err error)`
- `Status(ctx context.Context, root dt.DirPath, args *StatusArgs) (output string, err error)`
- `UnstageAll(moduleDir dt.DirPath) (out string, err error)`
- `UnstageFiles(ctx context.Context, repoRoot dt.DirPath, files []dt.RelFilepath) (err error)`

#### Types

- `BlockChangeType int`

- `CachedWorktree struct{}`
  - Properties
    - `Dir dt.DirPath`
  - Methods
    - `Checkout(ctx context.Context, ref string) (err error)`
    - `Close() (err error)`

- `ChangeBlock struct{}`
  - Properties
    - `ActualRange LineRange`
    - `CommitRange LineRange`
    - `Type BlockChangeType`

- `CommitLogEntry struct{}`
  - Properties
    - `AuthorDate string`
    - `Body string`
    - `Hash string`
    - `Subject string`

- `ConfigFile struct{}`
  - Methods
    - `AppendFilename(file dt.Filename) (err error)`
    - `AppendLine(line string) (err error)`
    - `AppendPathSegment(ps dt.PathSegment) (err error)`
    - `ContainsFilename(file dt.Filename) (contains bool, err error)`
    - `ContainsPathSegment(ps dt.PathSegment) (contains bool, err error)`
    - `EnsureFile() (ef dt.Filepath, err error)`

- `CreateTagArgs struct{}`
  - Properties
    - `Commit string`
    - `Message string`
    - `TagName string`

- `DiffHunk struct{}`
  - Properties
    - `Header HunkHeader`
    - `Lines []DiffLine`

- `DiffLine struct{}`
  - Properties
    - `Content string`
    - `NewLine int`
    - `OldLine int`
    - `Type DiffLineType`

- `DiffLineType int`

- `DiffStatEntry struct{}`
  - Properties
    - `Deletions int`
    - `Insertions int`
    - `Path string`

- `ExcludeFile struct{}`
  - Properties
    - `ConfigFile`

- `ExportStagedArgs struct{}`
  - Properties
    - `DestDir dt.DirPath`
    - `ModuleRelDir dt.PathSegments`
    - `Repo *Repo`

- `File struct{}`
  - Properties
    - `Filepath dt.RelFilepath`
    - `Status FileStatus`

- `FileChanges struct{}`
  - Properties
    - `ActualLines []string`
    - `ChangeBlocks []ChangeBlock`
    - `CommitLines []string`
    - `Path dt.RelFilepath`

- `FileDiff struct{}`
  - Properties
    - `Hunks []*DiffHunk`
    - `NewLines []string`
    - `NewPath dt.RelFilepath`
    - `OldLines []string`
    - `OldPath dt.RelFilepath`

- `FileFilter func(dt.RelFilepath) bool`

- `FileStatus struct{}`
  - Properties
    - `StagedChange StatusChangeType`
    - `Staging Staging`
    - `UnstagedChange StatusChangeType`

- `FilesChangedArgs struct{}`
  - Properties
    - `CommitHash string`
    - `Paths []string`

- `FilesMap map[dt.RelFilepath]File`

- `GitRef string`

- `GitRemote struct{}`
  - Properties
    - `Branch GitRef`
    - `Name RemoteName`
  - Methods
    - `IsValid() bool`
    - `String() string`

- `GitRunner struct{}`
  - Properties
    - `RepoRoot dt.DirPath`

- `HeaderRange struct{}`
  - Properties
    - `Count int`
    - `Start int`

- `HunkHeader struct{}`
  - Properties
    - `NewRange HeaderRange`
    - `OldRange HeaderRange`
    - `Text string`

- `IgnoreFile struct{}`
  - Properties
    - `ConfigFile`

- `InfoStore struct{}`
  - Properties
    - `Filename dt.RelFilepath`
    - `RepoPath dt.DirPath`
  - Methods
    - `ErrKV() ErrKV`
    - `GetDirPath() (dp dt.DirPath, err error)`
    - `GetFilepath() (fp dt.Filepath, err error)`
    - `Load() (data []byte, err error)`
    - `LoadJSON(data any, opts ...jsonv2.Options) (err error)`
    - `Save(data []byte) (err error)`
    - `SaveJSON(data any) (err error)`

- `LatestTagArgs struct{}`
  - Properties
    - `AllowNonSemver bool`
    - `IncludeUnreachable bool`
    - `ModuleRelPath dt.RelDirPath`

- `LineRange struct{}`
  - Properties
    - `Count int`
    - `Start int`

- `RemoteName string`

- `Repo struct{}`
  - Properties
    - `Branch GitRef`
    - `Remote GitRemote`
    - `Root dt.DirPath`
  - Methods
    - `Branches(ctx context.Context) (branches []string, err error)`
    - `CommitDiff(ctx context.Context, hash string) (diff string, err error)`
    - `CommitFileDiff(ctx context.Context, hash string, path string) (diff string, err error)`
    - `CommitsBetweenTags(ctx context.Context, fromTag string, toTag string, paths []string) (entries []CommitLogEntry, err error)`
    - `CommitsOnBranch(ctx context.Context, branch string, paths []string) (entries []CommitLogEntry, err error)`
    - `CommitsSinceTag(ctx context.Context, fromTag string, paths []string) (entries []CommitLogEntry, err error)`
    - `CompareRemoteTags(ctx context.Context, prefix string) (missingTags []string, err error)`
    - `CreateTag(ctx context.Context, args CreateTagArgs) (err error)`
    - `CurrentBranch(ctx context.Context) (ref GitRef, err error)`
    - `CurrentRemoteURL(ctx context.Context) (url dt.URL, err error)`
    - `DeleteRemoteTag(ctx context.Context, tagName string) (err error)`
    - `DeleteTag(ctx context.Context, tagName string) (err error)`
    - `DiffNameStatus(ctx context.Context, fromRef string, toRef string, patterns ...string) (newLines []string, err error)`
    - `DiffNumStat(ctx context.Context, fromRef string, toRef string, patterns ...string) ([]string, error)`
    - `DiffStatRange(ctx context.Context, fromRef string, toRef string, paths []string) (entries []DiffStatEntry, err error)`
    - `FetchTags(ctx context.Context) error`
    - `FilesChanged(ctx context.Context, args FilesChangedArgs) (files []string, err error)`
    - `FilesMap(ctx context.Context, args *StatusArgs) (m FilesMap, err error)`
    - `FindBaselineTag(ctx context.Context, moduleRelDir dt.PathSegments) (tag string, err error)`
    - `GetChangedFiles(ctx context.Context) (files []dt.RelFilepath, err error)`
    - `GetChangedFilesFiltered(ctx context.Context, filter FileFilter, _ *StatusArgs) (filtered []dt.RelFilepath, err error)`
    - `GetDiff(ctx context.Context, relPath dt.RelFilepath) (fileDiff *FileDiff, err error)`
    - `GetDiffRaw(ctx context.Context, path dt.RelFilepath) (diff string, err error)`
    - `GetFileAtHEAD(ctx context.Context, relPath dt.RelFilepath) (content []byte, err error)`
    - `GetFileChanges(ctx context.Context, relPath dt.RelFilepath) (changes *FileChanges, err error)`
    - `GetFilesDiffs(ctx context.Context, paths []dt.RelFilepath) (diff string, err error)`
    - `GetStagedDiff(ctx context.Context) (diff string, err error)`
    - `GetStagedFiles(ctx context.Context) (files []dt.RelFilepath, err error)`
    - `GetWorkingDiff(ctx context.Context) (diff string, err error)`
    - `IsDirty(ctx context.Context) (bool, error)`
    - `IsDirtyInPath(ctx context.Context, relPath dt.PathSegments) (bool, error)`
    - `LatestTag(ctx context.Context, headCommit string, args *LatestTagArgs) (latest string, err error)`
    - `OpenCachedWorktree(ctx context.Context) (wt *CachedWorktree, err error)`
    - `PushTag(ctx context.Context, tagName string) (err error)`
    - `RemoteTags(ctx context.Context, prefix string) (tags []string, err error)`
    - `RevParse(ctx context.Context, ref string) (string, error)`
    - `Status(ctx context.Context, args *StatusArgs) (output string, err error)`
    - `StatusCounts(ctx context.Context, args *StatusArgs) (counts StatusCounts, err error)`
    - `Tags(ctx context.Context, prefix string) (tags []string, err error)`
    - `UpstreamState(ctx context.Context) (us UpstreamState, err error)`

- `Staging byte`

- `StatusArgs struct{}`
  - Properties
    - `ExcludePaths []dt.PathSegments`
    - `HumanReadable bool`
    - `Path dt.PathSegments`

- `StatusChangeType byte`

- `StatusCounts struct{}`
  - Properties
    - `Staged int`
    - `Unstaged int`
    - `Untracked int`

- `Streamer struct{}`
  - Properties
    - `Stderr io.Writer`
    - `Stdout io.Writer`
  - Methods
    - `Commit(moduleDir dt.DirPath, message string) (err error)`
    - `StageModuleFiles(moduleDir dt.DirPath) (err error)`
    - `Status(moduleDir dt.DirPath) error`
    - `UnstageAll(moduleDir dt.DirPath) (err error)`

- `UpstreamState struct{}`
  - Methods
    - `Ahead() (ahead int)`
    - `Behind() (behind int)`
    - `String() (s string)`
    - `UpToDate() (utd bool)`

### Package: `gomcfg`
- Path: `./gommod/gomcfg`

#### Consts
- `ConfigFile dt.RelFilepath = "config.json"`
- `ConfigSlug dt.PathSegment = "gomion"`
- `DefaultQuiet = false`
- `DefaultVerbosity = cliutil.DefaultVerbosity`
- `RepoConfigDir dt.PathSegment = ".gomion"`
- `RepoConfigFile dt.Filename = "config.json"`
- `RepoConfigV1Version = 1`
- `RootConfigV1Schema = "https://gomion.github.io/schemas/v1/root-schema.json"`
- `RootConfigV1Version = 1`

#### Vars
- `ErrFailedToLoadCommitPlan = errors.New("failed to Load commit plan")`
- `ErrFailedToLoadRepoConfig = errors.New("failed to load repo config")`
- `ErrFailedToParseRepoConfig = errors.New("failed to parse repo config")`
- `ErrFailedToSaveCommitPlan = errors.New("failed to save commit plan")`
- `ErrParsingFlags = errors.New("error parsing flags")`

#### Funcs
- `ClearPlanTakes(cacheKey string) (err error)`
- `ComputeAnalysisCacheKey(files []dt.RelFilepath, analysisInput string) (cacheKey string)`
- `SavePlanTakes(cacheKey string, takes *PlanTakes) (err error)`
- `SaveRootConfigV1(config *RootConfigV1, args SaveRootConfigV1Args) (err error)`

#### Types

- `ArchivedBatchV1 struct{}`
  - Properties
    - `ArchivedAt time.Time`
    - `Batch BatchV1`
    - `CommitHash string`
    - `CommitMsg string`
    - `Reason string`
    - `Version int`

- `BatchV1 struct{}`
  - Properties
    - `Archived bool`
    - `CommitGroups []GroupV1`
    - `ContextPrompt string`
    - `CreatedAt string`
    - `FileAssignments []FileAssignmentV1`
    - `ForkedAt string`
    - `ID int`
    - `Label string`
    - `ParentBatchID int`
    - `RecommendationData *RecommendationDataV1`
    - `Source string`

- `BlockAssignmentV1 struct{}`
  - Properties
    - `Checksum string`
    - `GroupID int`
    - `Index int`
    - `LineGroupIDs []int`
    - `Type string`

- `ChangeSet struct{}`
  - Properties
    - `Files []string`
    - `Name string`
    - `Rationale string`

- `CommitPlanV1 struct{}`
  - Properties
    - `CommitReviews []CommitReviewDataV1`
    - `CommitScope string`
    - `Filesets []PlanFilesetV1`
    - `ModuleAtRoot bool`
    - `ModulePath string`
    - `RepoDir dirPath`
    - `TaggingState map[string]*TaggingStateV1`
    - `VerificationState map[string]*VerificationStateV1`
    - `Version int`
  - Methods
    - `GetVerificationState(modulePath string) *VerificationStateV1`
    - `IsVerificationValid(modulePath string, currentFilesHash string) bool`
    - `Load(ctx context.Context) (err error)`
    - `Save(repoRoot dt.DirPath) (err error)`
    - `SetVerificationState(modulePath string, passed bool, filesHash string, toolResults []ToolResultV1)`

- `CommitPlanV1Args struct{}`
  - Properties
    - `CommitScope gomion.CommitScope`
    - `ModulePath dt.RelDirPath`

- `CommitReviewDataV1 struct{}`
  - Properties
    - `ActiveBatchID int`
    - `Batches []BatchV1`
    - `ModulePath string`
    - `TreeUIState *TreeUIStateV1`

- `CompanionGroupV1 struct{}`
  - Properties
    - `Paths []string`
    - `TagWith string`

- `Config interface{}`
  - Methods
    - `Config()`

- `FileAssignmentV1 struct{}`
  - Properties
    - `Blocks []BlockAssignmentV1`
    - `Checksum string`
    - `File string`

- `FilePatchRange struct{}`
  - Properties
    - `AllLines bool`
    - `Hunks []HunkHeader`
    - `Path string`

- `Flags struct{}`
  - Properties
    - `InputPath string`
    - `ModuleDir string`
    - `OutputPath string`
  - Methods
    - `Flags()`
    - `GlobalFlags() *cliutil.GlobalFlags`
    - `Parse(args []string) (err error)`
    - `SetGlobalFlags(gFlags *cliutil.GlobalFlags)`

- `GroupV1 struct{}`
  - Properties
    - `ActiveMessageID string`
    - `Files []FileAssignmentV1`
    - `ID int`
    - `MessageCandidates []MessageCandidateV1`
    - `Name string`

- `HunkHeader struct{}`
  - Properties
    - `ContextAfter []string`
    - `ContextBefore []string`
    - `Header string`
    - `NewCount int`
    - `NewStart int`
    - `OldCount int`
    - `OldStart int`

- `InputData struct{}`
  - Properties
    - `AITakes *PlanTakes`
    - `ExistingPlans []StagingPlan`
    - `GitDiffOutput string`
    - `ModuleDir string`

- `LoadRootConfigV1Args struct{}`
  - Properties
    - `AppInfo appinfo.AppInfo`
    - `Options cfgstore.Options`

- `MessageCandidateV1 struct{}`
  - Properties
    - `AIModel string`
    - `Body string`
    - `Created string`
    - `ID string`
    - `Modified string`
    - `ParentID string`
    - `Source string`
    - `Subject string`

- `ModuleVerifyConfigV1 struct{}`
  - Properties
    - `LintTimeout string`
    - `Skip []string`
    - `TestFlags []string`

- `Options struct{}`
  - Properties
    - `Quiet bool`
    - `Verbosity int`
  - Methods
    - `Options()`

- `OptionsArgs struct{}`
  - Properties
    - `Quiet *bool`
    - `Verbosity *int`

- `OutputData struct{}`
  - Properties
    - `Plans []StagingPlan`

- `PlanFilesetV1 struct{}`
  - Properties
    - `Intents []PlanIntentV1`
    - `RelPath relFilepath`
  - Methods
    - `AddFiles(files gomion.FilesIntentMap) PlanFilesetV1`

- `PlanIntentV1 struct{}`
  - Properties
    - `Files []string`
    - `Intent intentSlug`
    - `Statuses map[string]gitutils.FileStatus`
  - Methods
    - `FilesLookupMap() map[string]struct{}`

- `PlanTake struct{}`
  - Properties
    - `Groups []ChangeSet`
    - `Number int`
    - `Theme string`

- `PlanTakes struct{}`
  - Properties
    - `CacheKey string`
    - `Takes []PlanTake`
    - `Timestamp string`

- `RecommendationDataV1 struct{}`
  - Properties
    - `IsOneCommit bool`
    - `RecommendationNumber int`
    - `TotalFiles int`
    - `TotalLines int`

- `RepoConfig struct{}`
  - Properties
    - `Modules map[string]struct {
	Name string   `json:"name"`
	Kind []string `json:"kind"`
}`
    - `Requires []struct {
	Path string `json:"path"`
}`

- `RepoConfigV1 struct{}`
  - Properties
    - `CompanionGroups []CompanionGroupV1`
    - `Verification *VerificationConfigV1`
    - `Version int`

- `RootConfigV1 struct{}`
  - Methods
    - `Bytes() []byte`
    - `Config()`
    - `Merge(rc cfgstore.RootConfig) cfgstore.RootConfig`
    - `Normalize(cfgstore.NormalizeArgs) (err error)`
    - `RootConfig()`
    - `String() string`

- `SaveRootConfigV1Args struct{}`
  - Properties
    - `AppInfo appinfo.AppInfo`

- `SharedTestConfigV1 struct{}`
  - Properties
    - `Description string`
    - `Path string`
    - `RunFor []string`

- `StagingPlan struct{}`
  - Properties
    - `Created string`
    - `Description string`
    - `Files []FilePatchRange`
    - `ID string`
    - `IsDefault bool`
    - `Modified string`
    - `Name string`
    - `Suggested bool`
    - `TakeNumber int`

- `TaggingStateV1 struct{}`
  - Properties
    - `Annotations map[string]string`
    - `ModulePath string`

- `ToolResultV1 struct{}`
  - Properties
    - `Command string`
    - `Duration string`
    - `Error string`
    - `Name string`
    - `Output string`
    - `Status string`

- `TreeUIStateV1 struct{}`
  - Properties
    - `ExpandedNodes map[string]bool`
    - `FocusedNodeID string`

- `VerificationConfigV1 struct{}`
  - Properties
    - `LintVersion string`
    - `Modules map[string]*ModuleVerifyConfigV1`
    - `SharedTests []SharedTestConfigV1`
    - `Timeout string`
    - `Tools []string`
  - Methods
    - `GetLintTimeout(modulePath string) time.Duration`
    - `GetTestFlags(modulePath string) []string`
    - `GetTimeout() time.Duration`
    - `GetTools(modulePath string, defaultTools []string) []string`
    - `ShouldSkip(modulePath string, toolName string) bool`

- `VerificationStateV1 struct{}`
  - Properties
    - `FilesHash string`
    - `LastVerified string`
    - `ModulePath string`
    - `Passed bool`
    - `ToolResults []ToolResultV1`

### Package: `gomcmds`
- Path: `./gommod/gomcmds`

#### Vars
- `ErrAlreadyManaged = errors.New("already managed")`
- `ErrCommand = errors.New("command")`
- `ErrConfigLoad = errors.New("config load")`
- `ErrConfigSave = errors.New("config save")`
- `ErrDuplicate = errors.New("duplicate")`
- `ErrFileOperation = errors.New("file operation")`
- `ErrFileWrite = errors.New("file write")`
- `ErrGrouping = errors.New("grouping")`
- `ErrInit = errors.New("init")`
- `ErrInitialization = errors.New("initialization")`
- `ErrInvalidFlags = errors.New("invalid flags")`
- `ErrMarkerNotFound = errors.New("marker not found")`
- `ErrModspec = errors.New("modspec")`
- `ErrParsing = errors.New("parsing")`
- `ErrProject = errors.New("project")`
- `ErrRepoRoot = errors.New("repo root")`
- `ErrRequires = errors.New("requires")`
- `ErrScan = errors.New("scan")`
- `ErrTree = errors.New("tree")`

#### Types

- `CommitCmd struct{}`
  - Properties
    - `*cliutil.CmdBase`
  - Methods
    - `Handle() (err error)`

- `HelpCmd struct{}`
  - Properties
    - `*cliutil.CmdBase`
  - Methods
    - `Handle() (err error)`

- `JSONResult struct{}`
  - Properties
    - `Duration string`
    - `Module string`
    - `Passed bool`
    - `StartedAt string`
    - `Tools []JSONToolResult`

- `JSONToolResult struct{}`
  - Properties
    - `Command string`
    - `Duration string`
    - `Error string`
    - `Name string`
    - `Output string`
    - `Status string`

- `PlanCmd struct{}`
  - Properties
    - `*cliutil.CmdBase`
  - Methods
    - `Handle() (err error)`

- `VerifyCmd struct{}`
  - Properties
    - `*cliutil.CmdBase`
  - Methods
    - `Handle() (err error)`

### Package: `gomion`
- Path: `./gommod/gomion`

#### Consts
- `AppDescr = "Golang-centric Multi-Purpose CLI Tool for Developers"`
- `AppName = "Gomion"`
- `AppSlug dt.PathSegment = "gomion-cli"`
- `CommitPlanFile dt.RelFilepath = "gomion/commit-plan.json"`
- `CommitPlanVersion = 1`
- `ConfigFile dt.RelFilepath = "config.json"`
- `ConfigSlug dt.PathSegment = "gomion"`
- `ExeName dt.Filename = "gomion"`
- `GitHubRepoURL dt.URL = "https://github.com/mikeschinkel/gomion"`
- `GitInfoFile dt.RelFilepath = "gomion.json"`
- `InfoURL = GitHubRepoURL`
- `LogFile = dt.RelFilepath(string(AppSlug) + ".log")`
- `LogPath dt.PathSegments = "logs"`
- `ProjectConfigPath = "." + ConfigSlug`

#### Vars
- `ErrInvalidFileIntent = errors.New("invalid file intent")`
- `ExtraInfo = map[string]any{
	"github_repo_url": GitHubRepoURL,
}`
- `Version = dt.Version(versionString)`

#### Funcs
- `EnsureLogger() *slog.Logger`
- `Logger() *slog.Logger`
- `PrintSlice[T any](s []T)`
- `RegisterSetLoggerFunc(fn setLoggerFunc)`
- `SetLogger(l *slog.Logger)`

#### Types

- `CommitScope string`

- `FileIntent byte`

- `FilesIntentMap = map[dt.RelFilepath]FileIntent`

- `IntentFilesMap map[FileIntent][]dt.RelFilepath`

- `Options struct{}`
  - Methods
    - `GlobalOptions() *cliutil.GlobalOptions`
    - `Options()`

- `OptionsArgs struct{}`
  - Properties
    - `GlobalOptions *cliutil.GlobalOptions`

- `SafeFilesIntentMap = dtx.SafeMap[dt.RelFilepath, FileIntent]`

- `SafeFilesObjectMap = dtx.SafeMap[dt.RelFilepath, *teatree.File]`

### Package: `gompkg`
- Path: `./gommod/gompkg`

#### Consts
- `ArchivePath dt.PathSegment = ".archive"`
- `CommitCandidatesPath = "candidates"`
- `JSONStatePersistenceFile dt.Filename = "gomion.json"`
- `StagingPlansPath = "plans"`
- `StagingSnapshotsPath = "snapshots"`

#### Vars
- `ArchiveSubdirs = []dt.PathSegments{
	"candidates",
	"snapshots",
}`
- `ErrAlreadyManaged = errors.New("already managed")`
- `ErrApplyIgnores = errors.New("apply ignores")`
- `ErrCannotExtractModulePath = errors.New("cannot extract module path")`
- `ErrCommand = errors.New("command")`
- `ErrCommitMsg = errors.New("error generating commit message")`
- `ErrConfigLoad = errors.New("config load")`
- `ErrConfigSave = errors.New("config save")`
- `ErrDuplicate = errors.New("duplicate")`
- `ErrEmptySubject = errors.New("empty commit subject")`
- `ErrFailedToCheckGitStatus = errors.New("failed to check git status")`
- `ErrFailedToParseCommitPlan = errors.New("failed to parse commit plan")`
- `ErrFailedToParseModulePath = errors.New("failed to parse module path")`
- `ErrFileOperation = errors.New("error during file operation")`
- `ErrFileWrite = errors.New("file write")`
- `ErrFindRepoError = errors.New("error attempting to find repository")`
- `ErrGoModuleNameNotParsed = errors.New("name for Go module not parsed")`
- `ErrGoModuleNotFound = errors.New("Go module not found")`
- `ErrGrouping = errors.New("grouping")`
- `ErrInit = errors.New("init")`
- `ErrInitialization = errors.New("initialization")`
- `ErrInvalidBatchSource = errors.New("invalid batch source")`
- `ErrInvalidCommitPlan = errors.New("invalid commit plan")`
- `ErrInvalidCommitReview = errors.New("invalid commit review")`
- `ErrInvalidField = errors.New("invalid field")`
- `ErrInvalidFlags = errors.New("invalid flags")`
- `ErrInvalidJSON = errors.New("invalid JSON")`
- `ErrMarkerNotFound = errors.New("marker not found")`
- `ErrModspec = errors.New("modspec")`
- `ErrModuleNotInRepo = errors.New("module is not in repo")`
- `ErrNoJSON = errors.New("no JSON in response")`
- `ErrNoRepoFoundForGoModule = errors.New("no repo found for Go module")`
- `ErrNoRepoRoot = errors.New("no repository root")`
- `ErrNotImplemented = errors.New("not implemented")`
- `ErrParsing = errors.New("parsing")`
- `ErrProject = errors.New("project")`
- `ErrRecommendationParsing = errors.New("recommendation response parsing")`
- `ErrRecommendationRequest = errors.New("recommendation request")`
- `ErrRepoRoot = errors.New("repo root")`
- `ErrRepoRootNotFound = errors.New("repo root not found")`
- `ErrRequires = errors.New("requires")`
- `ErrScan = errors.New("scan")`
- `ErrSerialization = errors.New("serialization")`
- `ErrTree = errors.New("tree")`
- `ProjectConfigSubdirs = []dt.PathSegments{
	"plans",
	"candidates",
	"snapshots",
}`

#### Funcs
- `AnalyzeTree(t *teadep.Tree, determineKind func(teadep.Node) (TargetKind, bool)) map[*teadep.Tree]*NodeMeta`
- `ArchiveBatch(repoRoot dt.DirPath, batch *CommitBatch, commitHash string, commitMsg string, reason string) (err error)`
- `ArchiveCandidate(modDir dt.DirPath, id dt.Identifier) (err error)`
- `ArchiveSnapshots(modDir dt.DirPath, daysOld int) (n int, err error)`
- `AutoDetectModule(startDir dt.DirPath) (moduleDir dt.DirPath, err error)`
- `BuildCommitRecommendationPrompt(fileBlocks map[dt.RelFilepath]*FileBlockInfo) (prompt string, totalFiles int, totalLines int)`
- `BuildDependencyTree(ctx context.Context, startRepoPath dt.DirPath, args *BuildDependencyTreeArgs) (tree *teadep.Tree, err error)`
- `BuildGroupingPrompt(req GroupingRequest) (prompt string)`
- `BuildStagedContent(commitLines []string, actualLines []string, changeBlocks []gitutils.ChangeBlock, blockInfos []*ChangeBlockInfo, batch *CommitBatch, filePath dt.RelFilepath, groupID int) []string`
- `ClearPlanTakes(cacheKey string) (err error)`
- `ComputeAnalysisCacheKey(files []dt.RelFilepath, analysisInput string) (cacheKey string)`
- `ComputeBlockChecksum(block gitutils.ChangeBlock, changes *gitutils.FileChanges) string`
- `ComputeStagingHash(stagedFiles []dt.RelFilepath) (hash string)`
- `DeleteCommitCandidate(modDir dt.DirPath, id dt.Identifier) (err error)`
- `DeleteSnapshot(modDir dt.DirPath, id dt.Identifier) (err error)`
- `DeleteStagingPlan(moduleDir dt.DirPath, id dt.Identifier) (err error)`
- `EmbedTree(markdownPath dt.Filepath, treeContent string, before bool) (err error)`
- `FindGoModFiles[P findGoModResultType](ctx context.Context, args FindGoModFilesArgs) (files []P, err error)`
- `FindRepoRoot(startPath dt.DirPath) (repoRoot dt.DirPath, err error)`
- `GenerateExampleTree(ctx context.Context, args GenerateExampleTreeArgs) (err error)`
- `GenerateMessage(ctx context.Context, moduleDir dt.DirPath, analysisResults *precommit.Results, agent *askai.Agent) (message string, err error)`
- `GenerateWithAnalysis(ctx context.Context, args GenerateWithAnalysisArgs) (message string, analysisResults *precommit.Results, err error)`
- `InitGomionDirectory(ctx context.Context, args InitGomionDirectoryArgs) (err error)`
- `IsCandidateStale(candidate *CommitCandidate, currentStagingHash string) bool`
- `LoadArchivedBatches(repoRoot dt.DirPath) (records []*gomcfg.ArchivedBatchV1, err error)`
- `LoadCommitCandidate(modDir dt.DirPath, id dt.Identifier) (cc *CommitCandidate, store *CandidateStore, err error)`
- `LoadStagingPlan(modDir dt.DirPath, id dt.Identifier) (sp *StagingPlan, store *PlanStore, err error)`
- `LoadStagingSnapshot(modDir dt.DirPath, id dt.Identifier) (ss *StagingSnapshot, store *SnapshotStore, err error)`
- `ParsePlanIntents(cfg []gomcfg.PlanIntentV1, fileset *PlanFileset) (entries map[dt.RelFilepath]*FileEntry, err error)`
- `ParseRFC3339(value string) (t time.Time, err error)`
- `ParseRelFilepaths(paths []string) (files []dt.RelFilepath, err error)`
- `ProjectConfigFilepath(projectDir dt.DirPath) (fp dt.Filepath, err error)`
- `ProjectConfigStore(projectDir dt.DirPath) (cs cfgstore.ConfigStore)`
- `RegenerateMessage(ctx context.Context, moduleDir dt.DirPath, analysisResults *precommit.Results, agent *askai.Agent, writer io.Writer) (message string, err error)`
- `RestoreStagingSnapshot(modDir dt.DirPath, id dt.Identifier) error`
- `SavePlanTakes(cacheKey string, takes *PlanTakes) (err error)`
- `SummarizeBlocks(blockInfo *FileBlockInfo) (summary string)`

#### Types

- `AIChangeSet struct{}`
  - Properties
    - `Files []string`
    - `Name string`
    - `Rationale string`

- `AITake struct{}`
  - Properties
    - `Groups []AIChangeSet`
    - `Number int`
    - `Theme string`

- `AITakesResponse struct{}`
  - Properties
    - `Takes []AITake`

- `ApplyIgnoreIntentsResult struct{}`
  - Properties
    - `ExcludedCount int`
    - `ExcludedFiles []dt.RelFilepath`
    - `IgnoredCount int`
    - `IgnoredFiles []dt.RelFilepath`

- `BatchSource string`

- `BlockAssignment struct{}`
  - Properties
    - `Checksum string`
    - `GroupID int`
    - `Index int`
    - `LineGroupIDs []int`
    - `Type string`
  - Methods
    - `IsLineInGroup(lineOffset int, groupID int) bool`

- `BuildDependencyTreeArgs struct{}`
  - Properties
    - `Config *Config`
    - `Logger *slog.Logger`
    - `RepoDirs []dt.DirPath`
    - `Writer cliutil.Writer`

- `CandidateStore struct{}`
  - Properties
    - `CandidateId dt.Identifier`
    - `ModuleDir dt.DirPath`
    - `cfgstore.ConfigStore`
  - Methods
    - `Archive() (err error)`
    - `Delete() (err error)`
    - `ListActive() (candidates []*CommitCandidate, err error)`
    - `Save(cc *CommitCandidate) (err error)`

- `ChangeBlockInfo struct{}`
  - Properties
    - `ActualRange gitutils.LineRange`
    - `Checksum string`
    - `CommitRange gitutils.LineRange`
    - `Index int`
    - `IsValid bool`
    - `Type gitutils.BlockChangeType`
  - Methods
    - `LineCount() int`

- `ChangeSet struct{}`
  - Properties
    - `Files []dt.RelFilepath`
    - `Name string`
    - `Rationale string`
  - Methods
    - `ToCfg() gomcfg.ChangeSet`

- `CommitBatch struct{}`
  - Properties
    - `Archived bool`
    - `ContextPrompt string`
    - `CreatedAt time.Time`
    - `FileAssignments []*FileAssignment`
    - `ForkedAt time.Time`
    - `Groups []*CommitGroup`
    - `ID int`
    - `Label string`
    - `ParentBatchID int`
    - `RecommendationMeta *RecommendationMeta`
    - `Source BatchSource`
  - Methods
    - `ApplyRecommendation(rec *CommitRecommendation, fileBlocks map[dt.RelFilepath]*FileBlockInfo)`
    - `AssignBlockToGroup(filePath dt.RelFilepath, blockChecksum string, groupID int, lineCount int)`
    - `ClearFileAssignments(filePath dt.RelFilepath)`
    - `DeduplicateFileAssignments() int`
    - `EnsureBlockAssignments(filePath dt.RelFilepath, blocks []*ChangeBlockInfo)`
    - `FileAssignmentVersion(filePath dt.RelFilepath) int`
    - `FileHasGroupAssignment(assignment *FileAssignment, groupID int) bool`
    - `FilePathsForGroup(groupID int) []dt.RelFilepath`
    - `FindBlockAssignment(filePath dt.RelFilepath, blockChecksum string) *BlockAssignment`
    - `GenerateLabel() string`
    - `GetAllGroupIDsForFile(filePath dt.RelFilepath) []int`
    - `GetGroupIDsForFile(filePath dt.RelFilepath, blocks []*ChangeBlockInfo) []int`
    - `GetLineGroupID(filePath dt.RelFilepath, blockChecksum string, lineOffset int) int`
    - `IsBlockAssigned(filePath dt.RelFilepath, blockChecksum string) bool`
    - `IsFileFullyUnassigned(filePath dt.RelFilepath, blocks []*ChangeBlockInfo) bool`
    - `IsForked() bool`
    - `IsFromRecommendation() bool`
    - `PruneStaleAssignments(validFiles map[dt.RelFilepath]*FileEntry) (removed int)`
    - `PruneStaleGroupReferences() (removed int)`
    - `RemoveFiles(paths map[dt.RelFilepath]bool) (removed int)`
    - `RemoveGroup(groupID int) (removedFilePaths map[dt.RelFilepath]bool)`
    - `SetLineGroupID(filePath dt.RelFilepath, blockChecksum string, lineOffset int, groupID int, lineCount int)`

- `CommitCandidate struct{}`
  - Properties
    - `AIModel string`
    - `AIProvider string`
    - `AnalysisHash string`
    - `Archived bool`
    - `Created time.Time`
    - `ID dt.Identifier`
    - `Message string`
    - `Modified time.Time`
    - `PlanID dt.Identifier`
    - `StagingHash string`

- `CommitGroup struct{}`
  - Properties
    - `Candidates *MessageCandidateSet`
    - `ID int`
    - `Name string`
  - Methods
    - `ActiveMessage() string`
    - `EnsureCandidates()`
    - `HasNonEmptyMessage() bool`
    - `SetMessage(message string)`

- `CommitMessageRequest struct{}`
  - Properties
    - `AnalysisResults *precommit.Results`
    - `Branch string`
    - `ConventionalCommits bool`
    - `MaxSubjectChars int`
    - `ModuleDir dt.DirPath`
    - `StagedDiff string`
    - `StagedFiles []string`

- `CommitMessageResponse struct{}`
  - Properties
    - `Body string`
    - `Raw string`
    - `Subject string`
  - Methods
    - `Message() string`

- `CommitPlan struct{}`
  - Properties
    - `CommitReviews map[string]*CommitReview`
    - `CommitScope gomion.CommitScope`
    - `Files map[dt.RelFilepath]*FileEntry`
    - `Filesets []*PlanFileset`
    - `ModuleAtRoot bool`
    - `ModulePath dt.RelDirPath`
    - `RepoRoot dt.DirPath`
    - `TaggingState map[string]*gomcfg.TaggingStateV1`
    - `VerificationState map[string]*gomcfg.VerificationStateV1`
  - Methods
    - `FilesSlice() []*teatree.File`
    - `FindPlanFileset(relPath dt.RelDirPath) (fs *PlanFileset, err error)`
    - `GetCommitReview(modulePath dt.RelDirPath) *CommitReview`
    - `GetFile(fp dt.RelFilepath) (f *teatree.File, found bool)`
    - `GetFileIntent(fp dt.RelFilepath) gomion.FileIntent`
    - `GetFilesWithIntent(intent gomion.FileIntent) (files []dt.RelFilepath)`
    - `HasFile(fp dt.RelFilepath) bool`
    - `HasFiles() bool`
    - `ModulePaths() (paths []dt.RelDirPath)`
    - `NumFiles() int`
    - `ParseModulePath(modPath string) (mp dt.RelDirPath, err error)`
    - `SetCommitReview(modulePath dt.RelDirPath, review *CommitReview)`
    - `SetFile(f *teatree.File)`
    - `SetFileIntent(fp dt.RelFilepath, intent gomion.FileIntent)`
    - `ToConfigV1() *gomcfg.CommitPlanV1`

- `CommitRecommendation struct{}`
  - Properties
    - `FileBlocks map[dt.RelFilepath]int`
    - `Groups []RecommendedGroup`
    - `IsOneCommit bool`
    - `TotalFiles int`
    - `TotalLines int`

- `CommitReview struct{}`
  - Properties
    - `ActiveBatchID int`
    - `Batches []*CommitBatch`
    - `ModulePath dt.RelDirPath`
    - `RepoRoot dt.DirPath`
    - `TreeUIState *TreeUIState`
  - Methods
    - `ActiveBatch() *CommitBatch`
    - `GetBatchByID(id int) *CommitBatch`
    - `HasBatches() bool`
    - `NextBatchID() int`
    - `NextRecommendationNumber() int`
    - `PruneStaleFiles(validFiles map[dt.RelFilepath]*FileEntry) (removed int, err error)`
    - `RemoveBatch(id int)`
    - `ToConfigV1() *gomcfg.CommitReviewDataV1`

- `CommitReviewArgs struct{}`
  - Properties
    - `Files []dt.RelFilepath`

- `Config struct{}`
  - Properties
    - `Logger *slog.Logger`
    - `ModuleSpecs []ModuleSpec`
    - `Options *gomion.Options`
    - `ScanDirs []dt.DirPath`
    - `Writer cliutil.Writer`
  - Methods
    - `Config()`

- `ConfigArgs struct{}`
  - Properties
    - `Logger *slog.Logger`
    - `Options *gomion.Options`
    - `Writer cliutil.Writer`

- `DiscoverRequiresArgs struct{}`
  - Properties
    - `Config *Config`
    - `Logger *slog.Logger`
    - `RepoRoot dt.DirPath`
    - `Writer cliutil.Writer`

- `EngineArgs struct{}`
  - Properties
    - `Config *Config`
    - `Logger *slog.Logger`
    - `RepoDirs []string`
    - `StartDir string`
    - `Writer cliutil.Writer`

- `EngineResult struct{}`
  - Properties
    - `Ahead int`
    - `Behind int`
    - `Branch gitutils.GitRef`
    - `InFluxDependencies []ModulePath`
    - `LeafModuleDir goutils.ModuleDir`
    - `LeafRepoDir goutils.RepoDir`
    - `LeafRepoModules []goutils.ModuleDir`
    - `LocalTagNotPushed bool`
    - `LocalTagNotPushedWarning string`
    - `MissingRemoteTags []string`
    - `Remote gitutils.GitRemote`
    - `StagedFiles int`
    - `StartBranch gitutils.GitRef`
    - `StartRemote gitutils.GitRemote`
    - `UnstagedFiles int`
    - `UntrackedFiles int`
    - `Verdict VerdictType`
    - `VerdictReason string`

- `FileAssignment struct{}`
  - Properties
    - `Blocks []*BlockAssignment`
    - `Checksum string`
    - `FilePath dt.RelFilepath`
    - `Version int`

- `FileBlockAssignment = FileAssignment`

- `FileBlockInfo struct{}`
  - Properties
    - `Blocks []*ChangeBlockInfo`
    - `FileChecksum string`
    - `FilePath dt.RelFilepath`
  - Methods
    - `GetBlockByIndex(blockIndex int) *ChangeBlockInfo`
    - `StagingActionForBatch(batch *CommitBatch, groupID int) StagingAction`

- `FileData struct{}`
  - Properties
    - `FileStatus gitutils.FileStatus`
    - `Hunks []Hunk`
    - `YOffset int`

- `FileEntry struct{}`
  - Properties
    - `File *teatree.File`
    - `Fileset *PlanFileset`
    - `Intent gomion.FileIntent`

- `FilePatchRange struct{}`
  - Properties
    - `AllLines bool`
    - `Hunks []HunkHeader`
    - `Path dt.RelFilepath`

- `FindGoModFilesArgs struct{}`
  - Properties
    - `Config *Config`
    - `ContinueOnErr bool`
    - `DirPaths []dt.DirPath`
    - `IncludeCleanRepos bool`
    - `Logger *slog.Logger`
    - `MatchBehavior dtx.MatchBehavior`
    - `ParseEntryFunc dtx.ParseEntryFunc`
    - `SilenceErrs bool`
    - `Writer cliutil.Writer`

- `GenerateExampleTreeArgs struct{}`
  - Properties
    - `Logger *slog.Logger`
    - `OutputFile string`
    - `PackageName string`
    - `RepoDirs []dt.DirPath`
    - `RepoPath dt.DirPath`
    - `Writer cliutil.Writer`

- `GenerateWithAnalysisArgs struct{}`
  - Properties
    - `Agent *askai.Agent`
    - `Logger *slog.Logger`
    - `ModuleDir dt.DirPath`
    - `Writer io.Writer`

- `GoMod struct{}`
  - Properties
    - `FilePath dt.Filepath`
    - `Logger *slog.Logger`
  - Methods
    - `Read() (paths []dt.Filepath, err error)`

- `GroupingFileInfo struct{}`
  - Properties
    - `BlockCount int`
    - `DiffSummary string`
    - `Path string`
    - `Status string`

- `GroupingRequest struct{}`
  - Properties
    - `ContextPrompt string`
    - `Files []GroupingFileInfo`

- `GroupingResponse struct{}`
  - Properties
    - `Groups []SuggestedGroup`

- `Hunk struct{}`
  - Properties
    - `AssignedToCS string`
    - `BaselineLines []string`
    - `ChangeLines []string`
    - `Header HunkHeader`

- `HunkHeader struct{}`
  - Properties
    - `ContextAfter []string`
    - `ContextBefore []string`
    - `Header string`
    - `NewCount int`
    - `NewStart int`
    - `OldCount int`
    - `OldStart int`

- `InitArgs struct{}`
  - Properties
    - `Config *Config`
    - `DirPath string`
    - `FilePath string`
    - `Logger *slog.Logger`
    - `Writer cliutil.Writer`

- `InitGomionDirectoryArgs struct{}`
  - Properties
    - `CommitChanges bool`
    - `ModuleDir dt.DirPath`

- `InitReposResult struct{}`
  - Properties
    - `Errors []error`
    - `Initialized int`
    - `Skipped int`

- `InputData struct{}`
  - Properties
    - `AITakes *PlanTakes`
    - `ExistingPlans []StagingPlan`
    - `GitDiffOutput string`
    - `ModuleDir dt.DirPath`

- `MessageCandidate struct{}`
  - Properties
    - `AIModel string`
    - `Body string`
    - `Created time.Time`
    - `ID string`
    - `Modified time.Time`
    - `ParentID string`
    - `Source MessageSource`
    - `Subject string`
  - Methods
    - `Clone() *MessageCandidate`
    - `FullMessage() string`
    - `IsAI() bool`
    - `IsEmpty() bool`
    - `IsForked() bool`
    - `SetMessage(fullMessage string)`

- `MessageCandidateSet struct{}`
  - Properties
    - `ActiveID string`
    - `Candidates []*MessageCandidate`
  - Methods
    - `AICount() int`
    - `Active() *MessageCandidate`
    - `Add(mc *MessageCandidate)`
    - `Clone() *MessageCandidateSet`
    - `Count() int`
    - `Delete(id string) bool`
    - `Fork(id string) *MessageCandidate`
    - `Get(id string) *MessageCandidate`
    - `HasAI() bool`
    - `IsEmpty() bool`
    - `SetActive(id string) bool`

- `MessageSource string`

- `Module struct{}`
  - Properties
    - `Kind ModuleKind`
    - `ModulePath ModulePath`
    - `RelDir dt.PathSegments`
    - `RepoRoot dt.DirPath`
    - `Requires []ModulePath`
    - `Versioned bool`
  - Methods
    - `RepoName() (name string)`
    - `ShortName() (name string)`

- `ModuleConfig struct{}`
  - Properties
    - `Kinds []ModuleKind`
    - `Name string`

- `ModuleExt struct{}`
  - Properties
    - `*goutils.Module`
  - Methods
    - `IsInFlux(ctx context.Context) (inFlux bool, reason string, err error)`
    - `Repo() *goutils.Repo`
    - `SetGraph(graph *goutils.ModuleGraph) (err error)`

- `ModuleKind int`

- `ModuleNode struct{}`
  - Properties
    - `*teadep.BaseNode`
    - `ModuleDir dt.DirPath`
    - `ModulePath goutils.ModulePath`
    - `RepoRoot dt.DirPath`

- `ModuleNodeArgs struct{}`
  - Properties
    - `Dependencies []teadep.Node`
    - `DisplayName string`

- `ModulePath string`

- `ModulePaths []ModulePath`

- `ModuleSet struct{}`
  - Properties
    - `Modules []*Module`
  - Methods
    - `Add(m *Module)`
    - `Get(modulePath ModulePath) (*Module, bool)`
    - `OrderModules() (ordered []*Module, err error)`
    - `RenderTree(opts TreeOptions) (output string, err error)`

- `ModuleSpec string`

- `ModuleSpecs []ModuleSpec`

- `Modules []*Module`

- `NodeMeta struct{}`
  - Properties
    - `MaxDepth int`
    - `ModuleKind TargetKind`
    - `ModuleKindSet bool`
    - `ReferenceCount int`

- `OutputData struct{}`
  - Properties
    - `Plans []StagingPlan`

- `OutputFormat string`

- `PlanArgs struct{}`
  - Properties
    - `Config *Config`
    - `Logger *slog.Logger`
    - `RepoDirs []string`
    - `Writer cliutil.Writer`

- `PlanFileset struct{}`
  - Properties
    - `CommitPlan *CommitPlan`
    - `RelPath dt.RelDirPath`
  - Methods
    - `FilesSlice() []*teatree.File`
    - `GetFileIntent(fp dt.RelFilepath) gomion.FileIntent`
    - `NumFiles() (num int)`
    - `SetFileIntent(fp dt.RelFilepath, fi gomion.FileIntent)`

- `PlanResult struct{}`
  - Properties
    - `Errors []error`
    - `Initialized int`
    - `Skipped int`

- `PlanStore struct{}`
  - Properties
    - `ModuleDir dt.DirPath`
    - `cfgstore.ConfigStore`
  - Methods
    - `Delete(sp *StagingPlan) (err error)`
    - `ListActive() (plans []*StagingPlan, err error)`
    - `Save(sp *StagingPlan) (err error)`

- `PlanTake struct{}`
  - Properties
    - `ChangeSet []ChangeSet`
    - `Number int`
    - `Theme string`
  - Methods
    - `ToCfg() gomcfg.PlanTake`

- `PlanTakes struct{}`
  - Properties
    - `CacheKey string`
    - `Takes []PlanTake`
    - `Timestamp time.Time`
  - Methods
    - `ToCfg() gomcfg.PlanTakes`

- `RecommendationGroupJSON struct{}`
  - Properties
    - `Files []string`
    - `Name string`

- `RecommendationMeta struct{}`
  - Properties
    - `IsOneCommit bool`
    - `RecommendationNumber int`
    - `TotalFiles int`
    - `TotalLines int`

- `RecommendationResponse struct{}`
  - Properties
    - `Groups []RecommendationGroupJSON`
    - `Recommendation string`

- `RecommendedGroup struct{}`
  - Properties
    - `FileCount int`
    - `Files []dt.RelFilepath`
    - `ID int`
    - `Name string`

- `ReleaseEngine struct{}`
  - Methods
    - `Run(ctx context.Context) (result *EngineResult, err error)`
    - `WithStreamingHook(hook StreamingHook) *ReleaseEngine`

- `RepoConfig struct{}`
  - Properties
    - `Modules map[dt.DirPath]ModuleConfig`
    - `Requires []RepoRequirement`

- `RepoNode struct{}`
  - Properties
    - `*teadep.BaseNode`
    - `URL dt.URL`

- `RepoRequirement struct{}`
  - Properties
    - `Path dt.TildeDirPath`

- `SnapshotFile struct{}`
  - Properties
    - `Hunks []HunkHeader`
    - `Path dt.RelFilepath`
    - `StagedAll bool`

- `SnapshotStore struct{}`
  - Properties
    - `ModuleDir dt.DirPath`
    - `cfgstore.ConfigStore`
  - Methods
    - `Archive(daysOld int) (archivedCount int, err error)`
    - `Delete() (err error)`
    - `ListActive() (snapshots []*StagingSnapshot, err error)`
    - `Restore() (err error)`
    - `Save(ss *StagingSnapshot) (err error)`

- `StagingAction int`

- `StagingPlan struct{}`
  - Properties
    - `Created time.Time`
    - `Description string`
    - `Files []FilePatchRange`
    - `ID dt.Identifier`
    - `IsDefault bool`
    - `Modified time.Time`
    - `Name string`
    - `Suggested bool`
    - `TakeNumber int`

- `StagingSnapshot struct{}`
  - Properties
    - `Files []SnapshotFile`
    - `Hash string`
    - `ID dt.Identifier`
    - `Label string`
    - `Timestamp time.Time`

- `StreamingHook func(message string)`

- `SuggestedGroup struct{}`
  - Properties
    - `Files []string`
    - `Name string`

- `TargetKind int`

- `TreeNode struct{}`
  - Properties
    - `Children []*TreeNode`
    - `Module *Module`

- `TreeOptions struct{}`
  - Properties
    - `ShowAll bool`
    - `ShowDirs bool`
    - `ShowExt bool`
    - `ShowPaths bool`

- `TreeUIState struct{}`
  - Properties
    - `ExpandedNodes map[string]bool`
    - `FocusedNodeID string`

- `UpdateRepoRequiresArgs struct{}`
  - Properties
    - `Config *Config`
    - `DirArg string`
    - `Logger *slog.Logger`
    - `Writer cliutil.Writer`

- `UpdateRepoRequiresResult struct{}`
  - Properties
    - `Config *Config`
    - `RepoRoot dt.DirPath`
    - `RequireCount int`

- `VerdictType string`

### Package: `gomtui`
- Path: `./gommod/gomtui`

#### Consts
- `BreadcrumbLines = 1`
- `ChangeBlockBgColor = "24"`
- `ChangeSetMetaFile dt.Filename = "meta.json"`
- `ChangeSetPatchFile dt.Filename = "staged.patch"`
- `ChangeSetsDir dt.PathSegment = "changesets"`
- `FocusedColor = "12"`
- `IndexFilename dt.Filename = "index"`
- `LeftPaneChromeWidth = 2`
- `MaxFileContentSize = 32 * 1024`
- `MaxFilePreviewSize = 128 * 1024`
- `PaneBorderLines = 2`
- `PaneHeightForDirectoryView = BreadcrumbLines + ViewFooterLines`
- `PaneHeightForFileView = BreadcrumbLines + ViewFooterLines`
- `SelectionBgColor = "7"`
- `TableBorderLines = 2`
- `TableChromeLines = TableBorderLines + TableHeaderLines + TableFooterLines`
- `TableFooterLines = 1`
- `TableHeaderLines = 1`
- `ViewChromeLines = BreadcrumbLines + ViewFooterLines + ViewSpacingLines`
- `ViewFooterLines = 1`
- `ViewSpacingLines = 1`

#### Vars
- `ANSIReset = "\x1b[0m"`
- `BreadcrumbCurrentStyle = lipgloss.NewStyle().
	Foreground(lipgloss.Color("46")).
	Bold(true)`
- `BreadcrumbParentStyle = lipgloss.NewStyle().
	Foreground(lipgloss.Color("34")).
	Bold(false)`
- `BreadcrumbSeparatorStyle = lipgloss.NewStyle().
	Foreground(lipgloss.Color("51"))`
- `ChangeBlockBgANSI = "\x1b[48;5;" + ChangeBlockBgColor + "m"`
- `CommitGroupColors = []lipgloss.Color{
	lipgloss.Color("#4CAF50"),
	lipgloss.Color("#2196F3"),
	lipgloss.Color("#FF9800"),
	lipgloss.Color("#9C27B0"),
	lipgloss.Color("#00BCD4"),
	lipgloss.Color("#F44336"),
	lipgloss.Color("#FFEB3B"),
	lipgloss.Color("#795548"),
}`
- `ErrCommit = errors.New("commit")`
- `ErrCreatingBatchAssignment = errors.New("creating batch assignment")`
- `ErrFileMissingFromCommitPlan = errors.New("file missing from commit plan")`
- `ErrGit = errors.New("git error")`
- `ErrGitChangeSet = errors.New("git changeset error")`
- `ErrGitIndex = errors.New("git index error")`
- `ErrLoadingBlockInfo = errors.New("loading block info")`
- `ErrLoadingFile = errors.New("error loading file")`
- `ErrLoadingHunkInfo = errors.New("loading hunk info")`
- `ErrNoChangedFiles = errors.New("no changed files")`
- `ErrNoFilesMarkedCommit = errors.New("no files marked for commit")`
- `ErrParsingCommitReview = errors.New("parsing commit review")`
- `ErrSyntaxHighlight = errors.New("syntax highlight")`
- `ErrVerificationFailed = errors.New("verification failed")`
- `ErrVerificationRequired = errors.New("verification required")`
- `ErrViewStackEmpty = errors.New("cannot push to empty stack - use NewViewStack instead")`
- `ErrViewStackUnderflow = errors.New("cannot pop - only one view remains")`
- `SelectionBgANSI = "\x1b[48;5;" + SelectionBgColor + "m"`
- `SingleCommitColor = lipgloss.Color("#4CAF50")`

#### Funcs
- `CalculateDirectoryIntent(node *FileIntentNode, intentionFunc func(dt.RelFilepath) gomion.FileIntent) gomion.FileIntent`
- `DetectChromaLexerName(filename dt.RelFilepath) (name string)`
- `EnsureTermGetSize(fd uintptr) (w int, h int, ok bool)`
- `FormatCommitPlural(count int) string`
- `FormatFilesPlural(count int) string`
- `FormatLinesPlural(count int) string`
- `FormatNumber(n int) string`
- `GetAllDescendantPaths(node *FileIntentNode) []dt.RelFilepath`
- `GetNodeChildData[T any](getter NodeChildrenGetter[T]) (datum []*T)`
- `HighlightCode(code string, language string) (result string, err error)`
- `HighlightLines(code string, language string) (lines []string, err error)`
- `RenderBreadcrumbs(trail []Breadcrumb, width int) (rendered string)`
- `StagingColor(s gitutils.Staging) string`
- `StatusChangeTypeColor(ct gitutils.StatusChangeType) string`

#### Types

- `AppDrillDownContext struct{}`
  - Properties
    - `CommitPlans *CommitPlanService`
    - `CommitScope gomion.CommitScope`
    - `Context context.Context`
    - `Height int`
    - `Logger *slog.Logger`
    - `UserRepo *gitutils.Repo`
    - `Width int`

- `AppKeyMap struct{}`
  - Properties
    - `Help key.Binding`
    - `Quit key.Binding`
    - `RefreshData key.Binding`
    - `Verify key.Binding`
    - `ViewVerification key.Binding`

- `AppModel struct{}`
  - Properties
    - `ActiveCS int`
    - `ActiveTake int`
    - `ChangeSets []*ChangeSet`
    - `CommitScope gomion.CommitScope`
    - `Config any`
    - `Height int`
    - `Keys AppKeyMap`
    - `Logger *slog.Logger`
    - `ModuleDir dt.DirPath`
    - `Notify teanotify.NotifyModel`
    - `Takes *gomcfg.PlanTakes`
    - `UserRepo *gitutils.Repo`
    - `ViewMode ViewMode`
    - `Width int`
    - `Writer cliutil.Writer`
  - Methods
    - `Context() context.Context`
    - `Init() (cmd tea.Cmd)`
    - `Update(msg tea.Msg) (_ tea.Model, cmd tea.Cmd)`
    - `View() string`

- `AppModelArgs struct{}`
  - Properties
    - `CommitScope gomion.CommitScope`
    - `Config any`
    - `Context context.Context`
    - `Logger *slog.Logger`
    - `UserRepo *gitutils.Repo`
    - `Writer cliutil.Writer`

- `BatchAssignmentKeyMap struct{}`
  - Properties
    - `AskAI key.Binding`
    - `AssignBlockGroup1 key.Binding`
    - `AssignBlockGroup2 key.Binding`
    - `AssignBlockGroup3 key.Binding`
    - `AssignBlockGroup4 key.Binding`
    - `AssignBlockGroup5 key.Binding`
    - `AssignBlockGroup6 key.Binding`
    - `AssignBlockGroup7 key.Binding`
    - `AssignBlockGroup8 key.Binding`
    - `AssignLineGroup1 key.Binding`
    - `AssignLineGroup2 key.Binding`
    - `AssignLineGroup3 key.Binding`
    - `AssignLineGroup4 key.Binding`
    - `AssignLineGroup5 key.Binding`
    - `AssignLineGroup6 key.Binding`
    - `AssignLineGroup7 key.Binding`
    - `AssignLineGroup8 key.Binding`
    - `CodeDown key.Binding`
    - `CodeGoToBottom key.Binding`
    - `CodeGoToTop key.Binding`
    - `CodePageDown key.Binding`
    - `CodePageUp key.Binding`
    - `CodeSelectAll key.Binding`
    - `CodeSelectDown key.Binding`
    - `CodeSelectUp key.Binding`
    - `CodeUp key.Binding`
    - `Commit key.Binding`
    - `CopyMessages key.Binding`
    - `CycleFocus key.Binding`
    - `EditMessage key.Binding`
    - `Exit key.Binding`
    - `GenerateMessage key.Binding`
    - `NewGroup key.Binding`
    - `PasteMessage key.Binding`
    - `Reorganize key.Binding`
    - `ScrollEnd key.Binding`
    - `ScrollHome key.Binding`
    - `ScrollLeft key.Binding`
    - `ScrollRight key.Binding`
    - `SelectMessage key.Binding`
    - `SwitchBatch key.Binding`
    - `ToggleLayout key.Binding`
    - `TreeCollapse key.Binding`
    - `TreeDown key.Binding`
    - `TreeExpand key.Binding`
    - `TreeUp key.Binding`
    - `UnassignBlock key.Binding`
    - `UnassignLine key.Binding`

- `BatchAssignmentModel struct{}`
  - Properties
    - `Keys BatchAssignmentKeyMap`
    - `Logger *slog.Logger`
  - Methods
    - `CanDrillDown() bool`
    - `CanDrillUp() bool`
    - `CanView() (canView bool)`
    - `ContentHeight() int`
    - `ContentWidth() int`
    - `CurrentBreadcrumb() string`
    - `GetKeyBindings() []teautils.KeyMeta`
    - `HandleDrillDown(msg DrillDownMsg, ctx AppDrillDownContext) (UIViewer, error)`
    - `Init() tea.Cmd`
    - `OnEnter() tea.Cmd`
    - `OnExit() tea.Cmd`
    - `StatusIndicators() (indicators []teastatus.StatusIndicator)`
    - `StatusMenuItems() (items []teastatus.MenuItem)`
    - `Update(msg tea.Msg) (tea.Model, tea.Cmd)`
    - `View() string`
    - `WithVerified(verified bool) UIViewer`

- `BatchAssignmentModelArgs struct{}`
  - Properties
    - `CommitFiles []dt.RelFilepath`
    - `Context context.Context`
    - `Height int`
    - `IsVerified bool`
    - `Logger *slog.Logger`
    - `ModulePath dt.RelDirPath`
    - `Repo *gitutils.Repo`
    - `Review *gompkg.CommitReview`
    - `Width int`

- `BatchAssignmentNode = teatree.Node[BatchAssignmentNodeData]`

- `BatchAssignmentNodeData struct{}`
  - Properties
    - `AssignmentVersion int`
    - `DivergentGroups []int`
    - `FilePath dt.RelFilepath`
    - `GroupID int`
    - `GroupName string`
    - `Kind BatchAssignmentNodeKind`

- `BatchAssignmentNodeKind int`

- `BatchAssignmentNodeProvider struct{}`
  - Properties
    - `teatree.NodeProvider[BatchAssignmentNodeData]`
  - Methods
    - `Icon(node *BatchAssignmentNode) string`
    - `Style(node *BatchAssignmentNode, tree *teatree.Tree[BatchAssignmentNodeData]) lipgloss.Style`
    - `Suffix(node *BatchAssignmentNode) string`
    - `Text(node *BatchAssignmentNode) string`

- `BatchAssignmentTreeModel struct{}`
  - Properties
    - `Logger *slog.Logger`
  - Methods
    - `CaptureTreeState() *gompkg.TreeUIState`
    - `EnsureFileInTree(filePath dt.RelFilepath) BatchAssignmentTreeModel`
    - `ExpandInitialLevel() BatchAssignmentTreeModel`
    - `FocusFile(filePath dt.RelFilepath) BatchAssignmentTreeModel`
    - `FocusedNode() *teatree.Node[BatchAssignmentNodeData]`
    - `Height() int`
    - `Init() tea.Cmd`
    - `LayoutWidth() int`
    - `RebuildTree() BatchAssignmentTreeModel`
    - `RestoreTreeState(state *gompkg.TreeUIState) BatchAssignmentTreeModel`
    - `SelectedFile() (file dt.RelFilepath, ok bool)`
    - `SetFileBlocks(fileBlocks map[dt.RelFilepath]*gompkg.FileBlockInfo) BatchAssignmentTreeModel`
    - `SetFocusedNode(nodeID string) BatchAssignmentTreeModel`
    - `SetSize(width int, height int) BatchAssignmentTreeModel`
    - `Tree() *teatree.Tree[BatchAssignmentNodeData]`
    - `Update(msg tea.Msg) (BatchAssignmentTreeModel, tea.Cmd)`
    - `UpdateDivergenceIndicators() BatchAssignmentTreeModel`
    - `View() string`

- `BatchListItem struct{}`
  - Methods
    - `ID() string`
    - `IsActive() bool`
    - `Label() string`

- `BlockMarker struct{}`
  - Properties
    - `LineCount int`
  - Methods
    - `IsBlockStart() bool`
    - `LineNo() int`
    - `PaneLine()`

- `Breadcrumb struct{}`
  - Properties
    - `PreStyled bool`
    - `Text string`

- `ChangeSet struct{}`
  - Properties
    - `Committed bool`
    - `Files []dt.RelFilepath`
    - `ID string`
    - `IndexFile dt.Filepath`
    - `Name string`
    - `Rationale string`
    - `TakeNumber int`
  - Methods
    - `CreateIndex(projectRoot dt.DirPath) (_ ChangeSet, err error)`
    - `LoadIndex(projectRoot dt.DirPath) (_ ChangeSet, err error)`
    - `MetaPath(projectRoot dt.DirPath) dt.Filepath`
    - `PatchPath(projectRoot dt.DirPath) dt.Filepath`
    - `StageHunk(file dt.RelFilepath, hunk gompkg.HunkHeader, repoRoot dt.DirPath) (_ ChangeSet, err error)`

- `CommandInvoker struct{}`
  - Properties
    - `Context context.Context`
    - `Logger *slog.Logger`

- `CommitGroupContext struct{}`
  - Properties
    - `Files []FileChangeSummary`
    - `GroupID int`
    - `GroupName string`
    - `TotalAdded int`
    - `TotalDeleted int`

- `CommitMessageEditor struct{}`
  - Properties
    - `Keys CommitMessageEditorKeyMap`
    - `Logger *slog.Logger`
  - Methods
    - `Candidates() *gompkg.MessageCandidateSet`
    - `FullMessage() string`
    - `HasOverlongLine() bool`
    - `Init() tea.Cmd`
    - `IsEditing() bool`
    - `IsGenerating() bool`
    - `Mode() CommitMessageEditorMode`
    - `RemoveGroupState(groupID int) CommitMessageEditor`
    - `RemoveStaleGroupStates(validGroupIDs map[int]bool) CommitMessageEditor`
    - `SetCandidates(cs *gompkg.MessageCandidateSet) CommitMessageEditor`
    - `SetGenerating(generating bool) CommitMessageEditor`
    - `SetGroup(id int, name string) CommitMessageEditor`
    - `SetSize(width int, height int) CommitMessageEditor`
    - `Update(msg tea.Msg) (CommitMessageEditor, tea.Cmd)`
    - `View() string`

- `CommitMessageEditorKeyMap struct{}`
  - Properties
    - `Cancel key.Binding`
    - `Clear key.Binding`
    - `Commit key.Binding`
    - `Edit key.Binding`
    - `Messages key.Binding`
    - `NextField key.Binding`
    - `PrevField key.Binding`
    - `Save key.Binding`

- `CommitMessageEditorMode int`

- `CommitMessageSavedMsg struct{}`
  - Properties
    - `Body string`
    - `GroupID int`
    - `Subject string`

- `CommitPlanService struct{}`
  - Methods
    - `GetOrLoad(repoRoot dt.DirPath, args gomcfg.CommitPlanV1Args) (plan *gompkg.CommitPlan, err error)`
    - `Save(repoRoot dt.DirPath, modulePath dt.RelDirPath, showAlert bool) tea.Cmd`

- `CommitResultKeyMap struct{}`
  - Properties
    - `Close key.Binding`
    - `PageDown key.Binding`
    - `PageUp key.Binding`
    - `ScrollDown key.Binding`
    - `ScrollUp key.Binding`

- `CommitResultModal struct{}`
  - Properties
    - `Keys CommitResultKeyMap`
  - Methods
    - `Close() CommitResultModal`
    - `Complete(title string, output string) CommitResultModal`
    - `Fail(output string) CommitResultModal`
    - `Init() tea.Cmd`
    - `IsOpen() bool`
    - `Open() CommitResultModal`
    - `OverlayModal(background string) (view string)`
    - `SetSize(width int, height int) CommitResultModal`
    - `Update(msg tea.Msg) (CommitResultModal, tea.Cmd)`
    - `View() (view string)`
    - `WasSuccess() bool`

- `CommitResultModalArgs struct{}`
  - Properties
    - `ScreenHeight int`
    - `ScreenWidth int`

- `CommitTargetKeyMap struct{}`
  - Properties
    - `Back key.Binding`
    - `Companions key.Binding`
    - `Select key.Binding`
    - `TogglePane key.Binding`

- `CommitTargetModel struct{}`
  - Properties
    - `Keys CommitTargetKeyMap`
    - `Logger *slog.Logger`
    - `UserRepo *gitutils.Repo`
  - Methods
    - `CanDrillDown() bool`
    - `CanDrillUp() bool`
    - `CanView() bool`
    - `ContentHeight() int`
    - `ContentWidth() int`
    - `GetKeyBindings() []teautils.KeyMeta`
    - `HandleDrillDown(msg DrillDownMsg, ctx AppDrillDownContext) (UIViewer, error)`
    - `Init() tea.Cmd`
    - `Initialize(config *gompkg.Config) (CommitTargetModel, error)`
    - `OnEnter() tea.Cmd`
    - `OnExit() tea.Cmd`
    - `StatusIndicators() []teastatus.StatusIndicator`
    - `StatusMenuItems() []teastatus.MenuItem`
    - `Update(msg tea.Msg) (tea.Model, tea.Cmd)`
    - `View() string`

- `CommitTargetModelArgs struct{}`
  - Properties
    - `AppModel *AppModel`
    - `Height int`
    - `ScanDirs []string`
    - `Width int`

- `CompanionState int`

- `CompatAnnotation int`

- `CondensedBlock struct{}`
  - Properties
    - `ChangedLines []string`
    - `ContextAfter []string`
    - `ContextBefore []string`
    - `IsTruncated bool`
    - `LineCount int`
    - `Type string`

- `ContextContentType int`

- `ContextInfoPaneModel struct{}`
  - Properties
    - `Logger *slog.Logger`
  - Methods
    - `Blur() ContextInfoPaneModel`
    - `CanScroll() bool`
    - `ClampScrollOffset() ContextInfoPaneModel`
    - `Clear() ContextInfoPaneModel`
    - `ContentType() ContextContentType`
    - `Focus() ContextInfoPaneModel`
    - `Init() tea.Cmd`
    - `IsFocused() bool`
    - `ScrollDown() ContextInfoPaneModel`
    - `ScrollUp() ContextInfoPaneModel`
    - `SetCommitGroupContext(ctx *CommitGroupContext) ContextInfoPaneModel`
    - `SetDirectoryContext(ctx *DirectoryContext) ContextInfoPaneModel`
    - `SetSize(width int, height int) ContextInfoPaneModel`
    - `SetUnassignedContext(ctx *UnassignedContext) ContextInfoPaneModel`
    - `Update(msg tea.Msg) (ContextInfoPaneModel, tea.Cmd)`
    - `View() string`

- `DiffPaneModel struct{}`
  - Methods
    - `Blur() DiffPaneModel`
    - `ClearSelection() DiffPaneModel`
    - `ExtendSelectionDown() DiffPaneModel`
    - `ExtendSelectionUp() DiffPaneModel`
    - `Focus() DiffPaneModel`
    - `GetSelectedLines() (start int, end int)`
    - `GoToBottom() DiffPaneModel`
    - `GoToTop() DiffPaneModel`
    - `Init() tea.Cmd`
    - `MoveCursorDown() DiffPaneModel`
    - `MoveCursorUp() DiffPaneModel`
    - `PageDown() DiffPaneModel`
    - `PageUp() DiffPaneModel`
    - `RawLines() []string`
    - `SetContent(content string, filename dt.RelFilepath) DiffPaneModel`
    - `SetGutter(chars []rune, colors []lipgloss.Color) DiffPaneModel`
    - `SetSize(width int, height int) DiffPaneModel`
    - `SetYOffset(yOffset int) DiffPaneModel`
    - `Update(msg tea.Msg) (DiffPaneModel, tea.Cmd)`
    - `View() string`
    - `YOffset() int`

- `DirectoryContext struct{}`
  - Properties
    - `DirPath dt.RelFilepath`
    - `Files []FileCondensedDiff`
    - `TotalBlocks int`
    - `TotalFiles int`

- `DrillDownMsg struct{}`
  - Properties
    - `Breadcrumb Breadcrumb`
    - `CompanionPaths []string`
    - `HasDependencies bool`
    - `IsVerified bool`
    - `ModulePath string`
    - `RepoRoot dt.DirPath`
    - `Selector UISelector`

- `DrillUpMsg struct{}`

- `DynamicBreadcrumb interface{}`
  - Methods
    - `CurrentBreadcrumb() string`

- `ExecuteCommitMsg struct{}`
  - Properties
    - `GroupID int`

- `FileBlockDetail struct{}`
  - Properties
    - `LineCount int`
    - `LineStart int`
    - `Type string`

- `FileChangeSummary struct{}`
  - Properties
    - `AddedLines int`
    - `Blocks []FileBlockDetail`
    - `DeletedLines int`
    - `DivergentGroups map[int]int`
    - `Path dt.RelFilepath`

- `FileCondensedDiff struct{}`
  - Properties
    - `Blocks []CondensedBlock`
    - `Path dt.RelFilepath`
    - `Status FileStatus`

- `FileContentModel struct{}`
  - Properties
    - `Logger *slog.Logger`
  - Methods
    - `Init() tea.Cmd`
    - `SetContent(content string, yOffset int) FileContentModel`
    - `SetFile(file *teatree.File) FileContentModel`
    - `SetSize(width int, height int) FileContentModel`
    - `SetYOffset(yOffset int) FileContentModel`
    - `Update(msg tea.Msg) (FileContentModel, tea.Cmd)`
    - `View() string`
    - `YOffset() int`

- `FileIntentKeyMap struct{}`
  - Properties
    - `ApplyIgnore key.Binding`
    - `Back key.Binding`
    - `Commit key.Binding`
    - `Exclude key.Binding`
    - `Ignore key.Binding`
    - `Omit key.Binding`
    - `ReversePane key.Binding`
    - `ReviewCommits key.Binding`
    - `Save key.Binding`
    - `TogglePane key.Binding`
    - `Verify key.Binding`
  - Methods
    - `IntentFromKeyMsg(msg tea.KeyMsg) (intent gomion.FileIntent, matched bool)`

- `FileIntentModel struct{}`
  - Properties
    - `CommitScope gomion.CommitScope`
    - `Err error`
    - `FileContent FileContentModel`
    - `FilesTable FilesTableModel`
    - `FocusPane Pane`
    - `FolderTree FileIntentTreeModel`
    - `IsContentView bool`
    - `Keys FileIntentKeyMap`
    - `Logger *slog.Logger`
    - `UserRepo *gitutils.Repo`
  - Methods
    - `CanDrillDown() bool`
    - `CanDrillUp() bool`
    - `CanView() bool`
    - `ContentHeight() int`
    - `ContentWidth() int`
    - `Context() context.Context`
    - `GetFileIntent(path dt.RelFilepath) (fi gomion.FileIntent)`
    - `GetKeyBindings() []teautils.KeyMeta`
    - `HandleDrillDown(msg DrillDownMsg, ctx AppDrillDownContext) (viewer UIViewer, err error)`
    - `HasDimensions() bool`
    - `Init() tea.Cmd`
    - `IntentFunc() IntentFunc`
    - `LeftPaneWidth() int`
    - `ModuleInfo() *goutils.ModuleInfo`
    - `OnEnter() tea.Cmd`
    - `OnExit() tea.Cmd`
    - `PaneHeight() int`
    - `PaneInnerHeight() int`
    - `Resize() FileIntentModel`
    - `RightPaneInnerWidth() int`
    - `RightPaneWidth() int`
    - `SetFileIntent(path dt.RelFilepath, fi gomion.FileIntent) FileIntentModel`
    - `StatusIndicators() (indicators []teastatus.StatusIndicator)`
    - `StatusMenuItems() []teastatus.MenuItem`
    - `Update(msg tea.Msg) (tea.Model, tea.Cmd)`
    - `View() string`
    - `WithUpdatedYOffset(path dt.RelFilepath, yOffset int) (_ FileIntentModel, err error)`

- `FileIntentModelArgs struct{}`
  - Properties
    - `CommitPlan *gompkg.CommitPlan`
    - `CommitScope gomion.CommitScope`
    - `CompanionPaths []dt.RelDirPath`
    - `Context context.Context`
    - `HasDependencies bool`
    - `Height int`
    - `Logger *slog.Logger`
    - `ModulePath dt.RelDirPath`
    - `PlanFileset *gompkg.PlanFileset`
    - `UserRepo *gitutils.Repo`
    - `Width int`

- `FileIntentNode = teatree.FileNode`

- `FileIntentNodeProvider struct{}`
  - Properties
    - `teatree.NodeProvider[teatree.File]`
  - Methods
    - `Style(node *teatree.FileNode, tree *teatree.Tree[teatree.File]) (style lipgloss.Style)`
    - `Suffix(node *FileIntentNode) string`
    - `Text(node *FileIntentNode) string`

- `FileIntentTree struct{}`
  - Methods
    - `HasTree() bool`
    - `SelectedFile() *teatree.File`
    - `SelectedNode() *teatree.FileNode`

- `FileIntentTreeModel struct{}`
  - Properties
    - `Logger *slog.Logger`
  - Methods
    - `FocusedNode() *teatree.FileNode`
    - `HasTree() bool`
    - `Init() tea.Cmd`
    - `LayoutWidth() int`
    - `MaxVisibleWidth() int`
    - `SelectedFile() *teatree.File`
    - `SelectedFilePath() dt.RelFilepath`
    - `SetFocusedNode(nodeID string)`
    - `SetSize(width int, height int) FileIntentTreeModel`
    - `Tree() *teatree.Tree[teatree.File]`
    - `Update(msg tea.Msg) (_ FileIntentTreeModel, cmd tea.Cmd)`
    - `View() string`

- `FileIntentTreeModelArgs struct{}`
  - Properties
    - `CommitPlan *gompkg.CommitPlan`
    - `CommitScope gomion.CommitScope`
    - `CompanionPaths []dt.RelDirPath`
    - `Height int`
    - `IntentFunc func(dt.RelFilepath) gomion.FileIntent`
    - `Logger *slog.Logger`
    - `ModulePath dt.RelDirPath`

- `FileMeta struct{}`
  - Properties
    - `EntryStatus dt.EntryStatus`
    - `ModTime time.Time`
    - `Permissions os.FileMode`
    - `Size int64`
    - `StagedChange gitutils.StatusChangeType`
    - `Staging gitutils.Staging`
    - `UnstagedChange gitutils.StatusChangeType`

- `FileStatus int`

- `FilesTableModel struct{}`
  - Methods
    - `Init() tea.Cmd`
    - `Ready() bool`
    - `SetBorderColor(color RGBColor) FilesTableModel`
    - `SetSize(width int, height int) FilesTableModel`
    - `Update(msg tea.Msg) (FilesTableModel, tea.Cmd)`
    - `View() string`

- `FilesTableModelArgs struct{}`
  - Properties
    - `Cmds *CommandInvoker`
    - `Files []*teatree.File`
    - `Height int`
    - `IntentFunc func(dt.RelFilepath) gomion.FileIntent`
    - `RelPath dt.RelDirPath`
    - `Width int`

- `FocusElement int`

- `FocusedPane int`

- `GenerateMessageRequestMsg struct{}`
  - Properties
    - `GroupID int`

- `HelpVisorModel struct{}`
  - Methods
    - `Close() HelpVisorModel`
    - `IsOpen() bool`
    - `Open(keysByCategory map[string][]teautils.KeyMeta) HelpVisorModel`
    - `OverlayOnView(mainView string) string`
    - `SetSize(width int, height int) HelpVisorModel`
    - `Update(msg tea.KeyMsg) (HelpVisorModel, tea.Cmd)`
    - `View() string`

- `IntentFunc func(path dt.RelFilepath) gomion.FileIntent`

- `MessageListItem struct{}`
  - Methods
    - `ID() string`
    - `IsActive() bool`
    - `Label() string`

- `ModuleInfoProvider interface{}`
  - Methods
    - `ModuleInfo() *goutils.ModuleInfo`

- `NodeChildrenGetter interface{}`
  - Methods
    - `Children() []*teatree.Node[T]`

- `OpenMessageSelectorMsg struct{}`

- `Pane int`

- `PaneLine interface{}`
  - Methods
    - `LineNo() int`
    - `PaneLine()`

- `PlaceholderLine struct{}`
  - Properties
    - `HunkLine int`
  - Methods
    - `IsWithinHunk() bool`
    - `LineNo() int`
    - `PaneLine()`

- `RGBColor string`

- `RecommendationAcceptedMsg struct{}`
  - Properties
    - `SaveFirst bool`

- `RecommendationCancelledMsg struct{}`

- `RecommendationData struct{}`
  - Properties
    - `Groups []RecommendedGroup`
    - `IsOneCommit bool`
    - `TotalFiles int`
    - `TotalLines int`

- `RecommendationKeyMap struct{}`
  - Properties
    - `Accept key.Binding`
    - `Cancel key.Binding`
    - `NextFocus key.Binding`
    - `PrevFocus key.Binding`
    - `Regenerate key.Binding`
    - `Reject key.Binding`
    - `ScrollDown key.Binding`
    - `ScrollUp key.Binding`
    - `SelectLeft key.Binding`
    - `SelectRight key.Binding`
    - `ToggleCheck key.Binding`

- `RecommendationModel struct{}`
  - Properties
    - `Keys RecommendationKeyMap`
  - Methods
    - `Close() RecommendationModel`
    - `Data() *RecommendationData`
    - `Init() tea.Cmd`
    - `IsOpen() bool`
    - `Open() RecommendationModel`
    - `OverlayModal(background string) (view string)`
    - `PreparingOpen() RecommendationModel`
    - `SaveCheckboxChecked() bool`
    - `SetData(data *RecommendationData) RecommendationModel`
    - `SetHasExistingAssignments(has bool) RecommendationModel`
    - `SetShowRegenerate(cached bool) RecommendationModel`
    - `SetSize(width int, height int) RecommendationModel`
    - `Update(msg tea.Msg) (RecommendationModel, tea.Cmd)`
    - `View() (view string)`
    - `WithBorderStyle(style lipgloss.Style) RecommendationModel`
    - `WithTitleStyle(style lipgloss.Style) RecommendationModel`

- `RecommendationModelArgs struct{}`
  - Properties
    - `HasExistingAssignments bool`
    - `ScreenHeight int`
    - `ScreenWidth int`
    - `Title string`

- `RecommendationRegenerateMsg struct{}`

- `RecommendationRejectedMsg struct{}`
  - Properties
    - `WasMultiple bool`

- `RecommendedGroup struct{}`
  - Properties
    - `FileCount int`
    - `Name string`

- `SelectAction int`

- `SetIntentCallback func(path dt.RelFilepath, disp gomion.FileIntent) tea.Cmd`

- `SplitDiffPaneModel struct{}`
  - Properties
    - `Logger *slog.Logger`
  - Methods
    - `Blur() SplitDiffPaneModel`
    - `CenterOnFirstChangeBlock() SplitDiffPaneModel`
    - `ClearSelection() SplitDiffPaneModel`
    - `CursorIndex() int`
    - `ExtendSelectionDown() SplitDiffPaneModel`
    - `ExtendSelectionUp() SplitDiffPaneModel`
    - `Focus() SplitDiffPaneModel`
    - `GetBlockIndexAtCursor() int`
    - `GetBlockRange() (start int, end int)`
    - `GetSelectedLines() (start int, end int)`
    - `GoToBottom() SplitDiffPaneModel`
    - `GoToTop() SplitDiffPaneModel`
    - `HasSelection() bool`
    - `Init() tea.Cmd`
    - `IsRowSelected(rowIdx int) bool`
    - `LineCount() int`
    - `MoveCursorDown() SplitDiffPaneModel`
    - `MoveCursorUp() SplitDiffPaneModel`
    - `PageDown() SplitDiffPaneModel`
    - `PageUp() SplitDiffPaneModel`
    - `RowCount() int`
    - `Rows() []SplitPaneRow`
    - `ScrollLeft() SplitDiffPaneModel`
    - `ScrollRight() SplitDiffPaneModel`
    - `ScrollToColumn(col int) SplitDiffPaneModel`
    - `ScrollToEnd() SplitDiffPaneModel`
    - `SelectAllBlocks() SplitDiffPaneModel`
    - `SelectCurrentBlock() SplitDiffPaneModel`
    - `SetContent(changes *gitutils.FileChanges, relPath dt.RelFilepath) SplitDiffPaneModel`
    - `SetGutter(chars []rune, colors []lipgloss.Color) SplitDiffPaneModel`
    - `SetSize(splitContentWidth int, height int) SplitDiffPaneModel`
    - `ToggleBlockSelection() SplitDiffPaneModel`
    - `Update(msg tea.Msg) (SplitDiffPaneModel, tea.Cmd)`
    - `View() string`

- `SplitPaneRow struct{}`
  - Properties
    - `ActualLine PaneLine`
    - `BlockIndex int`
    - `CommitLine PaneLine`
    - `LineOffset int`

- `TUI struct{}`
  - Properties
    - `Config any`
    - `Logger *slog.Logger`
    - `Writer cliutil.Writer`
  - Methods
    - `Run(ctx context.Context, startDir dt.DirPath) (err error)`

- `TUIArgs struct{}`
  - Properties
    - `Config any`
    - `Logger *slog.Logger`
    - `Writer cliutil.Writer`

- `TaggingKeyMap struct{}`
  - Properties
    - `AnnotateBreaking key.Binding`
    - `AnnotateNonBreaking key.Binding`
    - `Back key.Binding`
    - `ClearAnnotation key.Binding`
    - `CreateTag key.Binding`
    - `CycleFocus key.Binding`
    - `EditMsg key.Binding`
    - `End key.Binding`
    - `Home key.Binding`
    - `PageDown key.Binding`
    - `PageUp key.Binding`
    - `PushTag key.Binding`
    - `ScrollDown key.Binding`
    - `ScrollUp key.Binding`
    - `ToggleHide key.Binding`
    - `ToggleLayout key.Binding`

- `TaggingModel struct{}`
  - Properties
    - `Keys TaggingKeyMap`
    - `Logger *slog.Logger`
  - Methods
    - `CanDrillDown() bool`
    - `CanDrillUp() bool`
    - `CanView() (canView bool)`
    - `ContentHeight() int`
    - `ContentWidth() int`
    - `CurrentBreadcrumb() string`
    - `GetKeyBindings() []teautils.KeyMeta`
    - `HandleDrillDown(_ DrillDownMsg, _ AppDrillDownContext) (UIViewer, error)`
    - `Init() tea.Cmd`
    - `OnEnter() tea.Cmd`
    - `OnExit() tea.Cmd`
    - `StatusIndicators() []teastatus.StatusIndicator`
    - `StatusMenuItems() []teastatus.MenuItem`
    - `Update(msg tea.Msg) (tea.Model, tea.Cmd)`
    - `View() string`

- `TaggingModelArgs struct{}`
  - Properties
    - `CommitPlan *gompkg.CommitPlan`
    - `Context context.Context`
    - `Height int`
    - `Logger *slog.Logger`
    - `ModulePath dt.RelDirPath`
    - `Repo *gitutils.Repo`
    - `Width int`

- `TaggingNode = teatree.Node[TaggingNodeData]`

- `TaggingNodeData struct{}`
  - Properties
    - `Annotation CompatAnnotation`
    - `CommitHash string`
    - `CompanionPath string`
    - `CompanionState CompanionState`
    - `FilePath string`
    - `IsNextTag bool`
    - `Kind TaggingNodeKind`
    - `Signal goutils.CommitSignalType`
    - `TagName string`

- `TaggingNodeKind int`

- `TaggingNodeProvider struct{}`
  - Properties
    - `teatree.NodeProvider[TaggingNodeData]`
  - Methods
    - `Icon(_ *TaggingNode) string`
    - `Style(node *TaggingNode, tree *teatree.Tree[TaggingNodeData]) lipgloss.Style`
    - `Suffix(node *TaggingNode) string`
    - `Text(node *TaggingNode) string`

- `TaggingTreeModel struct{}`
  - Properties
    - `Logger *slog.Logger`
  - Methods
    - `AllCommitsClassified() bool`
    - `AnnotatedCount() (count int)`
    - `ComputeUnifiedFinding(autoFinding goutils.FindingType) goutils.FindingType`
    - `FocusedNode() *TaggingNode`
    - `FocusedNodeUnderNextTag() bool`
    - `GetAnnotation(hash string) CompatAnnotation`
    - `HasBreakingAnnotation() bool`
    - `HideAnnotated() bool`
    - `HideNonTaggable() bool`
    - `Init() tea.Cmd`
    - `LayoutWidth() int`
    - `NeedsFilesLoad() (hash string, needed bool)`
    - `NeedsTagCommitsLoad() (tagName string, needed bool)`
    - `RebuildTree() TaggingTreeModel`
    - `SetAnnotation(hash string, annotation CompatAnnotation) TaggingTreeModel`
    - `SetCommitFiles(hash string, files []string) TaggingTreeModel`
    - `SetCompanions(companions []companionData) TaggingTreeModel`
    - `SetData(commits []gitutils.CommitLogEntry, tags []string, nextTagLabel string) TaggingTreeModel`
    - `SetNextTagLabel(label string) TaggingTreeModel`
    - `SetSize(width int, height int) TaggingTreeModel`
    - `SetTagCommits(tag string, commits []gitutils.CommitLogEntry) TaggingTreeModel`
    - `ToggleHideAnnotated() TaggingTreeModel`
    - `ToggleHideNonTaggable() TaggingTreeModel`
    - `Update(msg tea.Msg) (TaggingTreeModel, tea.Cmd)`
    - `View() string`

- `TextLine struct{}`
  - Properties
    - `Text string`
  - Methods
    - `LineNo() int`
    - `PaneLine()`

- `UISelector string`

- `UIViewer interface{}`
  - Methods
    - `CanDrillDown() bool`
    - `CanDrillUp() bool`
    - `CanView() bool`
    - `ContentHeight() int`
    - `ContentWidth() int`
    - `GetKeyBindings() []teautils.KeyMeta`
    - `HandleDrillDown(msg DrillDownMsg, ctx AppDrillDownContext) (UIViewer, error)`
    - `OnEnter() tea.Cmd`
    - `OnExit() tea.Cmd`
    - `StatusIndicators() []teastatus.StatusIndicator`
    - `StatusMenuItems() []teastatus.MenuItem`
    - `tea.Model`

- `UnassignedContext struct{}`
  - Properties
    - `FileCount int`
    - `Files []FileChangeSummary`

- `VerifiedStateUpdater interface{}`
  - Methods
    - `WithVerified(verified bool) UIViewer`

- `VerifyKeyMap struct{}`
  - Properties
    - `Background key.Binding`
    - `Cancel key.Binding`
    - `Close key.Binding`
    - `GotoBottom key.Binding`
    - `GotoTop key.Binding`
    - `PageDown key.Binding`
    - `PageUp key.Binding`
    - `Reverify key.Binding`
    - `ScrollDown key.Binding`
    - `ScrollLeft key.Binding`
    - `ScrollRight key.Binding`
    - `ScrollUp key.Binding`
    - `ToggleExpand key.Binding`

- `VerifyModel struct{}`
  - Properties
    - `Keys VerifyKeyMap`
    - `Logger *slog.Logger`
  - Methods
    - `AddOutputLine(toolName string, line string) VerifyModel`
    - `AddToolResult(tr goutils.ToolResult) VerifyModel`
    - `CancelContext() context.Context`
    - `Close() VerifyModel`
    - `Complete(result *goutils.VerifyResult) VerifyModel`
    - `HasLastResult() bool`
    - `Init() tea.Cmd`
    - `IsBackground() bool`
    - `IsOpen() bool`
    - `IsRunning() bool`
    - `OutputLineCount() int`
    - `OverlayModal(background string) (view string)`
    - `Result() *goutils.VerifyResult`
    - `SetSize(width int, height int) VerifyModel`
    - `ShowCachedResult(moduleInfo *goutils.ModuleInfo, result *goutils.VerifyResult) VerifyModel`
    - `ShowLastOutput() VerifyModel`
    - `Start(ctx context.Context, moduleInfo *goutils.ModuleInfo) VerifyModel`
    - `State() VerifyState`
    - `Update(msg tea.Msg) (VerifyModel, tea.Cmd)`
    - `View() (view string)`

- `VerifyModelArgs struct{}`
  - Properties
    - `Logger *slog.Logger`
    - `ScreenHeight int`
    - `ScreenWidth int`

- `VerifyState int`

- `ViewMode int`

- `ViewStack struct{}`
  - Methods
    - `Breadcrumbs() []Breadcrumb`
    - `CanDrillUp() bool`
    - `Current() UIViewer`
    - `Depth() int`
    - `Pop() (cmd tea.Cmd, err error)`
    - `Push(viewer UIViewer, breadcrumb Breadcrumb) (cmd tea.Cmd, err error)`
    - `UpdateCurrent(updated UIViewer)`

### Package: `goutils`
- Path: `./gommod/goutils`

#### Consts
- `DefaultCLITimeout = 10 * time.Minute`
- `DefaultLintVersion = "v2.1.6"`
- `DefaultTUITimeout = 24 * time.Hour`
- `DefaultTimeout = DefaultCLITimeout`
- `GoModFile dt.Filename = "go.mod"`
- `GoplsModulePath = "golang.org/x/tools/gopls@latest"`
- `LintModulePath = "github.com/golangci/golangci-lint/v2/cmd/golangci-lint"`
- `TidyOutputPrefix = "[tidy] "`

#### Vars
- `ErrCacheClean = errors.New("cache clean")`
- `ErrGopls = errors.New("gopls failed")`
- `ErrInvalidModule = errors.New("invalid module")`
- `ErrLint = errors.New("lint failed")`
- `ErrLoadingPackages = errors.New("error loading packages")`
- `ErrMissingTypeInfo = errors.New("missing type information")`
- `ErrModuleNotFound = errors.New("module not found")`
- `ErrModulesNotFoundForRepo = errors.New("modules not found for repository")`
- `ErrMultipleGoModulesFound = errors.New("multiple Go modules found")`
- `ErrNoGoModuleFound = errors.New("no Go modules found")`
- `ErrOnPackageLoad = errors.New("error on package load")`
- `ErrRepoRootNotFound = errors.New("repo root not found")`
- `ErrTest = errors.New("test failed")`
- `ErrTidy = errors.New("tidy failed")`
- `ErrToolExecution = errors.New("tool execution failed")`
- `ErrToolNotFound = errors.New("tool not found")`
- `ErrToolTimeout = errors.New("tool timeout")`
- `ErrToolchainMismatch = errors.New("toolchain mismatch")`
- `ErrVerification = errors.New("verification")`
- `ErrVet = errors.New("vet failed")`

#### Funcs
- `AllTools() []string`
- `FindRepoRoot(startPath dt.DirPath) (repoRoot dt.DirPath, err error)`

#### Types

- `APIChange struct{}`
  - Properties
    - `Description string`
    - `Entity string`
    - `Signature string`
    - `Type string`

- `APICompatResult struct{}`
  - Properties
    - `Additions []APIChange`
    - `BaselineTag string`
    - `BreakingChanges []APIChange`
    - `Modifications []APIChange`
    - `Verdict FindingType`
  - Methods
    - `AnalysisSummary(format OutputFormat) string`

- `APIDiffDirsOptions struct{}`
  - Properties
    - `ExcludeInternalPackages bool`

- `APIDiffReport struct{}`
  - Properties
    - `LoadErrors error`
    - `Packages []PackageChanges`
  - Methods
    - `HasBreakingChanges() bool`
    - `WritePackageChanges(w io.Writer)`

- `ASTDiffResult struct{}`
  - Properties
    - `DocChanges []string`
    - `FuncChanges []FuncChange`
    - `StructTagChanges []string`
    - `TypeChanges []TypeChange`
    - `Verdict FindingType`
  - Methods
    - `AnalysisSummary(format OutputFormat) string`

- `AnalysisResult interface{}`
  - Methods
    - `AnalysisSummary(format OutputFormat) string`

- `CommitMessageFindings struct{}`
  - Properties
    - `BreakingCount int`
    - `FeatCount int`
    - `Finding FindingType`
    - `FixCount int`
    - `HighestSignal CommitSignalType`
    - `TotalCommits int`

- `CommitSignalType string`

- `DependencyState struct{}`
  - Properties
    - `InFlux bool`
    - `Path ModulePath`
    - `Reason string`
    - `Replace string`
    - `Version dt.Version`

- `FindingType string`

- `FuncChange struct{}`
  - Properties
    - `ChangeType string`
    - `Description string`
    - `FuncName string`
    - `Signature string`

- `LoadedModule struct{}`
  - Properties
    - `Error error`
    - `Packages PackagesMap`

- `Module struct{}`
  - Properties
    - `Filepath dt.Filepath`
    - `Graph *ModuleGraph`
    - `Path ModulePath`
    - `Replaces []Replace`
    - `Requires []Require`
  - Methods
    - `AnalyzeStatus() (status Status)`
    - `Dir() dt.DirPath`
    - `HasReplaceDirectives() bool`
    - `Key() ModuleKey`
    - `Load() (err error)`
    - `LooksPublishable() bool`
    - `Repo() *Repo`
    - `RequireDirs() []ModuleDir`
    - `RequiredModulePaths() []ModulePath`
    - `SetGraph(graph *ModuleGraph) error`

- `ModuleDir = dt.DirPath`

- `ModuleDirMap map[ModuleDir]struct{}`

- `ModuleGraph struct{}`
  - Properties
    - `GoModFiles []dt.Filepath`
    - `Logger *slog.Logger`
    - `ModuleDirByModulePath map[ModulePath]ModuleDirMap`
    - `ModulesByModuleDir map[ModuleDir]*Module`
    - `ModulesMapByModulePathByRepoDir ModulesMapByModulePathByRepoDir`
    - `RepoDir dt.DirPath`
    - `RepoDirsByModuleDir RepoDirsByModuleDir`
    - `ReposByModuleDir map[ModuleDir]*Repo`
    - `ReposByRepoDir map[RepoDir]*Repo`
    - `Writer cliutil.Writer`
  - Methods
    - `Build() (err error)`
    - `Traverse() (result *TraverseResult, err error)`

- `ModuleGraphArgs struct{}`
  - Properties
    - `Logger *slog.Logger`
    - `Writer cliutil.Writer`

- `ModuleInfo struct{}`
  - Properties
    - `Dir dt.DirPath`
    - `Name string`
    - `RelPath dt.RelDirPath`
    - `RepoRoot dt.DirPath`

- `ModuleKey string`

- `ModuleMapByModulePath = *dtx.OrderedMap[ModulePath, *Module]`

- `ModulePath string`

- `ModulesMapByModulePathByRepoDir = map[RepoDir]ModuleMapByModulePath`

- `OutputFormat string`

- `PackageChanges struct{}`
  - Properties
    - `Breaking []string`
    - `ImportPath dt.DirPath`
    - `Informational []string`
    - `NonBreaking []string`

- `PackagePath = dt.DirPath`

- `PackagesMap map[PackagePath]*types.Package`

- `PathVersion struct{}`
  - Properties
    - `Path ModulePath`
    - `Version dt.Version`
  - Methods
    - `PathAt() string`
    - `PathAtVersion() string`
    - `String() string`

- `Replace struct{}`
  - Properties
    - `New PathVersion`
    - `Old PathVersion`

- `Repo struct{}`
  - Properties
    - `DirPath RepoDir`
    - `ModuleGraph *ModuleGraph`
  - Methods
    - `ModulePaths() (mps []ModulePath)`
    - `Modules() (modules []*Module)`
    - `RequireDirs() (requireDirs []ModuleDir)`
    - `SetGraph(graph *ModuleGraph) (err error)`
    - `UniqueModulePaths() (unique []ModulePath)`

- `RepoDir = dt.DirPath`

- `RepoDirsByModuleDir = *dtx.OrderedMap[ModuleDir, RepoDir]`

- `Require struct{}`
  - Properties
    - `Indirect bool`
    - `PathVersion`

- `Status struct{}`
  - Properties
    - `Deps []DependencyState`
    - `InFlux bool`

- `TestSignalsResult struct{}`
  - Properties
    - `CoverageSignal string`
    - `Finding FindingType`
    - `ModifiedTests []string`
    - `NewTestCount int`
    - `NewTests []string`
    - `RemovedTests []string`
  - Methods
    - `AnalysisSummary(format OutputFormat) string`

- `TidyChangeInfo struct{}`
  - Properties
    - `GoModChanged bool`
    - `GoSumChanged bool`
  - Methods
    - `FilesChanged() []string`

- `ToolResult struct{}`
  - Properties
    - `Command string`
    - `Duration time.Duration`
    - `Error error`
    - `Name string`
    - `Output string`
    - `Status ToolStatus`
  - Methods
    - `Passed() bool`

- `ToolRunnerArgs struct{}`
  - Properties
    - `LintVersion string`
    - `OnOutputLine func(toolName string, line string)`
    - `TestFlags []string`
    - `Timeout time.Duration`

- `ToolRunnerFunc func(ctx context.Context, moduleDir dt.DirPath, args ToolRunnerArgs) ToolResult`

- `ToolStatus int`

- `TraverseResult struct{}`
  - Properties
    - `RepoModules *dtx.OrderedMap[RepoDir, []ModuleDir]`

- `TypeChange struct{}`
  - Properties
    - `ChangeType string`
    - `Description string`
    - `TypeName string`

- `VerifyArgs struct{}`
  - Properties
    - `CanaryDir dt.DirPath`
    - `Ctx context.Context`
    - `FailFast bool`
    - `LintTimeout time.Duration`
    - `LintVersion string`
    - `Logger *slog.Logger`
    - `Modules []dt.DirPath`
    - `OnOutputLine func(toolName string, line string)`
    - `OnProgress func(ToolResult)`
    - `TestFlags []string`
    - `Timeout time.Duration`
    - `Tools []string`

- `VerifyResult struct{}`
  - Properties
    - `AllPassed bool`
    - `Duration time.Duration`
    - `FinishedAt time.Time`
    - `Module dt.RelDirPath`
    - `StartedAt time.Time`
    - `Tools []ToolResult`

- `VersionSuggestions struct{}`
  - Properties
    - `Breaking string`
    - `Compatible string`

### Package: `precommit`
- Path: `./gommod/precommit`

#### Vars
- `ErrCacheNotFound = errors.New("cache not found")`
- `ErrPrecommit = errors.New("precommit error")`

#### Funcs
- `ClearPersistedResult(cacheKey string) (err error)`
- `ComputeCacheKey(moduleDir dt.DirPath, stagedFiles []dt.RelFilepath) string`
- `InteractiveRestage(ctx context.Context, groups []CommitGroup, repo *gitutils.Repo) (err error)`
- `PersistResult(result *Results, cacheKey string) (err error)`

#### Types

- `AnalyzeArgs struct{}`
  - Properties
    - `CacheKey string`
    - `ModuleDir dt.DirPath`

- `CommitGroup struct{}`
  - Properties
    - `Files []dt.RelFilepath`
    - `Rationale string`
    - `Suggested bool`
    - `Title string`

- `GroupingArgs struct{}`
  - Properties
    - `AIAgent *askai.Agent`
    - `Analysis Results`
    - `StagedFiles []dt.RelFilepath`

- `MultiCommitFlowArgs struct{}`
  - Properties
    - `AIAgent *askai.Agent`
    - `AnalysisResults *Results`
    - `ModuleDir dt.DirPath`

- `Results struct{}`
  - Properties
    - `API goutils.APICompatResult`
    - `AST goutils.ASTDiffResult`
    - `BaselineTag string`
    - `ModulePath string`
    - `OverallVerdict goutils.FindingType`
    - `Tests goutils.TestSignalsResult`
    - `Timestamp time.Time`
  - Methods
    - `FormatForAI() string`
    - `FormatForTerminal() string`

## Module: `./test`

