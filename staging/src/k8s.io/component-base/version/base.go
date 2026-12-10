package version

var (
	gitMajor = "1"
	gitMinor = "38"
	gitVersion   = "v1.38.0-rc.1-vs1"
	gitCommit    = "3372e512f3f2214c813925899f96c0a485178164"
	gitTreeState = "clean"
	buildDate = "2026-12-10T14:10:08Z"
)

const (
	// DefaultKubeBinaryVersion is the hard coded k8 binary version based on the latest K8s release.
	// It is supposed to be consistent with gitMajor and gitMinor, except for local tests, where gitMajor and gitMinor are "".
	// Should update for each minor release!
	DefaultKubeBinaryVersion = "1.38"
)
