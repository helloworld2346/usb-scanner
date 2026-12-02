package drive

type Drive struct {
	Path  string `json:"path"`
	Label string `json:"label"`
}

func List() []Drive {
	return list()
}
