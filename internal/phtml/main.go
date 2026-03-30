package phtml

import (
	"fmt"
	"log"
	"os"
	"regexp"
	"strconv"
	"strings"
)

type DocDataHtml struct {
	Html         string
	Url          string
	HtmlDiffs    map[string]string
	MainElements map[string]*HtmlElement
	Debug        bool
	FileInfo     struct {
		Dir string
		Num int
	}
}

type HtmlElement struct {
	Tag         string
	Type        string
	Capture     string
	Atts        []string
	Reg         *RegexStrings
	DocElements []*DocumentElement
}

type DocumentElement struct {
	Type     string
	Content  map[string][]string
	Raw      string
	Sequence int
}

type RegexStrings struct {
	OpenTag        string
	CloseTag       string
	Content        string
	Empty          string
	CaptureContent string
	CaptureEmpty   string
	CaptureAtts    map[string]string
}

func (res *RegexStrings) Init(tag string, atts []string) error {
	// RegexStrings
	var sb strings.Builder
	res.CaptureAtts = make(map[string]string)
	//res.OpenTag = `<(TAG_HERE\b[^>]*?)>`
	sb.WriteString(`<(`)
	sb.WriteString(tag)
	sb.WriteString(`\b[^>]*?`)
	sb.WriteString(`)>`)
	res.OpenTag = sb.String()
	sb.Reset()
	//res.CloseTag = `</(TAG_HERE)>`
	sb.WriteString(`</(`)
	sb.WriteString(tag)
	sb.WriteString(`)>`)
	res.CloseTag = sb.String()
	sb.Reset()
	//
	res.Content = `\s*(.*?)\s*`
	sb.WriteString(res.OpenTag)
	sb.WriteString(res.Content)
	sb.WriteString(res.CloseTag)
	res.CaptureContent = sb.String()
	sb.Reset()
	//
	res.Empty = `\s*`
	sb.WriteString(res.OpenTag)
	sb.WriteString(res.Empty)
	sb.WriteString(res.CloseTag)
	res.CaptureEmpty = sb.String()
	sb.Reset()
	//res.TargetAtt = `<TAG_HERE\b[^>]*?\sATT_HERE="([^"]*?)"[^>]*?>`
	if len(atts) > 0 {
		for _, att := range atts {
			sb.WriteString(`<`)
			sb.WriteString(tag)
			sb.WriteString(`\b[^>]*?\s`)
			sb.WriteString(att)
			sb.WriteString(`="([^"]*?)"[^>]*?>`)
			res.CaptureAtts[att] = sb.String()
			sb.Reset()
		}
	}
	//res.CaptureAtts = `([a-zA-Z0-9_-]+)="([^>]*)"`
	return nil
}

func (ddh *DocDataHtml) Clear() error {
	// DocDataHtml
	// init filesys
	fileObj, err := os.ReadDir(ddh.FileInfo.Dir)
	if err != nil {
		log.Printf("failed with FileDir = %s", ddh.FileInfo.Dir)
		return err
	}
	// delete old files
	for _, file := range fileObj {
		if !strings.Contains(file.Name(), "00") {
			err := os.Remove(ddh.FileInfo.Dir + file.Name())
			if err != nil {
				log.Printf("failed for file")
				return err
			}
		}
	}
	return nil
}

func (ddh *DocDataHtml) MakeDiff(diffString string) error {
	// DocDataHtml
	if ddh.HtmlDiffs == nil {
		ddh.HtmlDiffs = make(map[string]string)
	}
	ddh.HtmlDiffs[diffString] = ddh.Html
	ddh.SaveDiff(diffString)
	return nil
}

func (ddh *DocDataHtml) SaveDiff(diffString string) error {
	// DocDataHtml
	var fileNumString string
	if ddh.FileInfo.Num < 10 {
		fileNumString = fmt.Sprintf("0%d", ddh.FileInfo.Num)
	} else {
		fileNumString = strconv.Itoa(ddh.FileInfo.Num)
	}
	filepath := ddh.FileInfo.Dir + "curl_" + fileNumString + "_" + diffString + ".html"
	err := os.WriteFile(filepath, []byte(fmt.Sprintf("%s", ddh.HtmlDiffs[diffString])), 0644)
	if err != nil {
		log.Printf("\nFailed to save: %s\n", filepath)
	} else {
		fmt.Printf("\nSuccessful save: %s\n", filepath)
	}
	ddh.FileInfo.Num++
	return err
}

func (ddh *DocDataHtml) Init() error {
	// DocDataHtml
	// eventually input vars
	ddh.Debug = true
	ddh.FileInfo.Dir = "/Users/eshim/projects/gofind/pages/"
	ogFilePath := ddh.FileInfo.Dir + "curl_000_target.html"
	ddh.MainElements = make(map[string]*HtmlElement)
	// generate target html elements
	err := ddh.GenerateTags()
	if err != nil {
		return err
	}
	// clear temp files
	err = ddh.Clear()
	if err != nil {
		return err
	}

	// load original html
	htmlInput, err := os.ReadFile(ogFilePath)
	if err != nil {
		log.Printf("Error reading input file: %v", err)
		return err
	}
	ddh.Html = string(htmlInput)

	//
	ddh.HtmlDiffs = make(map[string]string)
	err = ddh.MakeDiff("init")
	if err != nil {
		return err
	}

	ddh.Html = strings.ReplaceAll(ddh.Html, "><", ">\n<")
	ddh.MakeDiff("split")
	if err != nil {
		return err
	}
	return nil
}

func (ddh *DocDataHtml) GenerateTags() error {
	// DocDataHtml, HtmlElement
	targetTags := []string{"p", `a`, `link`, `img`, "title", "h1", "h2", "h3", "h4", "h5", "h6", "ol", "ul"}
	// populate tags
	for _, tag := range targetTags {
		var htel = &HtmlElement{}
		//
		htel.Reg = &RegexStrings{}
		htel.Capture = "content"
		atts := []string{}
		switch tag {
		case "a":
			htel.Type = "ref"
			atts = []string{"href"}
		case "link":
			htel.Type = "ref"
			htel.Capture = "contained"
			atts = []string{"href", "rel"}
		case "img":
			htel.Type = "image"
			htel.Capture = "contained"
			atts = []string{"src"}
		case "title", "h1", "h2", "h3", "h4", "h5", "h6":
			htel.Type = "header"
		case "ul", "ol":
			htel.Type = "list"
		case "p":
			htel.Type = "text"
		default:
		} // end switch
		htel.Atts = atts
		err := htel.Reg.Init(tag, atts)
		htel.Tag = tag
		if err != nil {
			log.Printf("GenerateTags: RegexStrings.Init() failed with: %v", err)
			return err
		}
		ddh.MainElements[tag] = htel
	}
	return nil
}

func (htel *HtmlElement) FindTag(htmlText string) error {
	// *HtmlElement, &DocumentElement
	var reString string
	// make reg string based on capture method for tag
	switch htel.Capture {
	case "content":
		reString = htel.Reg.CaptureContent
	case "contained":
		reString = htel.Reg.OpenTag
	}
	reTag := regexp.MustCompile(reString)
	// get indicies where text starts and stops
	tagIndices := reTag.FindAllStringSubmatchIndex(htmlText, -1)
	for _, tidx := range tagIndices {
		dcel := &DocumentElement{}
		dcel.Type = htel.Type
		dcel.Raw = htmlText[tidx[0]:tidx[1]]
		dcel.Sequence = tidx[0]
		dcel.Content = make(map[string][]string)
		htel.DocElements = append(htel.DocElements, dcel)
	} // end for
	return nil
}

func (htel *HtmlElement) ParseElements() error {
	// *HtmlElement, *DocumentElement
	for _, dcel := range htel.DocElements {

		re := regexp.MustCompile(htel.Reg.OpenTag)
		tagMatch := re.FindStringSubmatch(dcel.Raw)
		attMatch := tagMatch
		var els []string
		openString := tagMatch[0]

		switch htel.Tag {
		case "a":
			// text
			re = regexp.MustCompile(htel.Reg.CaptureContent)
			tagMatch = re.FindStringSubmatch(dcel.Raw)
			dcel.Content["text"] = []string{tagMatch[2]}
			// attributes
			//log.Printf("\nopenString = %s\n", openString)
			//log.Printf("\ncaptureString = %s\n", htel.Reg.CaptureAtts["href"])
			re = regexp.MustCompile(htel.Reg.CaptureAtts["href"])
			attMatch = re.FindStringSubmatch(openString)
			dcel.Content["url"] = []string{attMatch[1]}

		case "link":
			// text
			//log.Printf("\nopenString = %s\n", openString)
			//log.Printf("\ncaptureString = %s\n", htel.Reg.CaptureAtts["href"])
			re = regexp.MustCompile(htel.Reg.CaptureAtts["rel"])
			attMatch = re.FindStringSubmatch(openString)
			dcel.Content["text"] = []string{attMatch[1]}
			// attributes
			re = regexp.MustCompile(htel.Reg.CaptureAtts["href"])
			attMatch = re.FindStringSubmatch(openString)
			dcel.Content["url"] = []string{attMatch[1]}

		case "img":
			// text
			//log.Printf("\nopenString = %s\n", openString)
			//log.Printf("\ncaptureString = %s\n", htel.Reg.CaptureAtts["src"])
			// attributes
			re = regexp.MustCompile(htel.Reg.CaptureAtts["src"])
			attMatch = re.FindStringSubmatch(openString)
			dcel.Content["src"] = []string{attMatch[1]}
			// text i.e. filename
			els = strings.Split(dcel.Content["src"][0], "/")
			dcel.Content["text"] = []string{els[len(els)-1]}

		case "title", "h1", "h2", "h3", "h4", "h5", "h6":
			// text
			re = regexp.MustCompile(htel.Reg.CaptureContent)
			tagMatch = re.FindStringSubmatch(dcel.Raw)
			dcel.Content["text"] = []string{tagMatch[2]}
			// header level
			if htel.Tag == "title" {
				dcel.Content["header"] = []string{"1"}
			} else {
				dcel.Content["header"] = []string{strings.ReplaceAll(htel.Tag, "h", "")}
			}

		case "ul", "ol":
			// get  list text
			re = regexp.MustCompile(htel.Reg.CaptureContent)
			tagMatch := re.FindStringSubmatch(dcel.Raw)
			listContent := tagMatch[2]
			// regex the list elements
			res := &RegexStrings{}
			res.Init("li", []string{})
			reList := regexp.MustCompile(res.CaptureContent)
			listMatches := reList.FindAllStringSubmatch(listContent, -1)
			for _, lm := range listMatches {
				dcel.Content[htel.Tag] = append(dcel.Content[htel.Tag], lm[2])
			}

		case "p":
			re = regexp.MustCompile(htel.Reg.CaptureContent)
			tagMatch = re.FindStringSubmatch(dcel.Raw)
			dcel.Content["text"] = []string{tagMatch[2]}

		default:

		} // end switch
	}

	return nil
}
