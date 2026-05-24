package matches

const (
	MatchRoute     = "/matches"
	MatchFindRoute = "/matches/{token}"
)

type NameTokenPair struct {
	Name  string `json:"name"`
	Token string `json:"token"`
}

type TargetWrapper struct {
	Target string `json:"target"`
}

type NamesWrapper struct {
	Names map[string][]string `json:"names"`
}
