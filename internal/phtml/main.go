package phtml

type DocDataAll struct {
	FileDir  string
	Html     string
	Markdown string
	Debug    bool
	Filenum  int
	//
	TargetTags map[string]struct{}
	LocalTags  map[string]struct{}
	AllTags    map[string]struct{}
	//
}

func (dda *DocDataAll) htmlMakeTargetTags() error {
	targetTags := []string{"html", "p", "li", `a`, `link`, `img`, "title", "h1", "h2", "h3", "h4", "h5", "h6", "head", "body", "ol", "ul", "span"}
	for _, tag := range targetTags {
		dda.TargetTags[tag] = struct{}{}
	}
	return nil
}
