package gomion

// CommitScope indicates whether the commit plan is for a module or entire repo
type CommitScope string

const (
	ModuleScope CommitScope = "module"
	RepoScope   CommitScope = "repo"
)

func ParseCommitScope(s string) (cs CommitScope, err error) {
	switch s {
	case "module":
		cs = ModuleScope
	case "repo":
		cs = RepoScope
	default:
		err = NewErr(MsgErr("invalid commit scope"), "commit_scope", s)
	}
	return cs, err
}
