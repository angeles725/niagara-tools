package javasrc

// IsDoName reports whether name is written as an action's do<Action> handler: "do" and an upper case letter.
func IsDoName(name string) bool {
	return len(name) > 2 && name[:2] == "do" && name[2] >= 'A' && name[2] <= 'Z'
}
