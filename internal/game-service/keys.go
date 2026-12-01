package gameservice

const (
	streamMatches     = "matches"
	groupGameService  = "game-service"
	streamMatchResult = "match_results"
)

func matchPodKey(matchID string) string { return "match:" + matchID + ":pod" }
