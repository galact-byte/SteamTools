package steam

type ProgressFunc func(current, total int, steamID, message string)

func emitProgress(fn ProgressFunc, current, total int, steamID, message string) {
	if fn != nil {
		fn(current, total, steamID, message)
	}
}
