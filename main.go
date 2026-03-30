// vim: ts=2 sts=2 sw=2 et

package main

import (
	"fmt"
	"log"
	"os"
	"regexp"
	"strconv"
	"strings"
)

// JobData (`struct`) holds the categorized information
type JobData struct {
	Title            string
	Description      string
	Hours            string
	Location         string
	Pay              string
	Responsibilities []string
	Qualifications   []string
}

func (dda *DocDataAll) saveFileMd(filename string) error {
	var fileNumString string
	if dda.Filenum < 10 {
		fileNumString = fmt.Sprintf("0%d", dda.Filenum)
	} else {
		fileNumString = strconv.Itoa(dda.Filenum)
	}
	filepath := dda.FileDir + "curl_" + fileNumString + "_" + filename + ".md"
	err := os.WriteFile(filepath, []byte(fmt.Sprintf("%s", dda.Markdown)), 0644)
	if err != nil {
		log.Printf("\nFailed to save: %s\n", filepath)
	} else {
		fmt.Printf("\nSuccessful save: %s\n", filepath)
	}
	dda.Filenum++
	return err
}

func (dda *DocDataAll) htmlMakeTargetTags() error {
	targetTags := []string{"html", "p", "li", `a`, `link`, `img`, "title", "h1", "h2", "h3", "h4", "h5", "h6", "head", "body", "ol", "ul", "span"}
	for _, tag := range targetTags {
		dda.TargetTags[tag] = struct{}{}
	}
	return nil
}

// ==================================== MAIN ====================================
// ==================================== MAIN ====================================
func main() {
	dda := &DocDataAll{}
	dda.FileDir = "/Users/eshim/projects/gofind/pages/"
	dda.Debug = false
	dda.Filenum = 1
	dda.TargetTags = make(map[string]struct{})
	dda.LocalTags = make(map[string]struct{})
	dda.AllTags = make(map[string]struct{})

	fileObj, err := os.ReadDir(dda.FileDir)
	if err != nil {
		log.Printf("failed with FileDir = %s", dda.FileDir)
	}
	for _, file := range fileObj {
		if !strings.Contains(file.Name(), "00") {
			err := os.Remove(dda.FileDir + file.Name())
			if err != nil {
				log.Printf("failed for file")
			}
		}
	}

	inputFile := dda.FileDir + "curl_000_target.html"
	htmlInput, err := os.ReadFile(inputFile)
	if err != nil {
		log.Fatalf("Error reading input file: %v", err)
	}
	dda.Html = string(htmlInput)

	// ====== Init ======
	_ = dda.htmlMakeTargetTags()

	// ====== Clean Text ======
	// First, get raw clean text to categorize
	err = dda.htmlStripStyle()
	err = dda.saveFile("strip_style")
	// replave <em> and <b> etc
	_ = dda.htmlReplaceTextTags()
	err = dda.saveFile("replace_text")
	// Split up tags
	_ = dda.htmlAddLineBreaks()
	err = dda.saveFile("line_breaks")

	// ====== Process Tags ======
	// Get Tag Info
	_ = dda.htmlGetUniqueTags()
	err = dda.saveFile("unique_tags")
	// Remove Tags
	_ = dda.htmlRemoveAllTags()
	err = dda.saveFile("remove_all")
	// Tag raw text blocks as <p>
	_ = dda.htmlTagRawText()
	err = dda.saveFile("tag_raw")
	_ = dda.htmlSetMarkers()
	err = dda.saveFile("set_markers")

	dda.Debug = true
	//
	_ = dda.htmlFormatMarkdown()
	err = dda.saveFileMd("format_md")
	//

	//fmt.Printf("GetPairTags: tagPair[1]: --%s--\n", tagPair[1])
	// Text Finding
	//htmlText, textElements, err := htmlGetKeyTags(htmlText)

	//fmt.Printf("\nProcessed %s and wrote structured results to %s\n", inputFile, styleFile)
}

type DocDataAll struct {
	FileDir   string
	Html      string
	Markdown  string
	Debug     bool
	Filenum   int
	ReStrings RegexStrings
	//
	TargetTags map[string]struct{}
	LocalTags  map[string]struct{}
	AllTags    map[string]struct{}
	//
	DocElements []DocumentElement
}

func (dda *DocDataAll) makeMarkdown() {
	dda.Markdown = dda.Html
	for _, de := range dda.DocElements {
		fmt.Printf("makeMD: marker = %s, markdown = %s\n", de.Marker, de.Markdown)
		dda.Markdown = strings.ReplaceAll(dda.Markdown, de.Marker, de.Markdown)
	}
}

func (dda *DocDataAll) htmlFormatMarkdown() error {
	funcString := "FormatMarkdown():"
	dda.Markdown = dda.Html
	if dda.Debug {
		fmt.Printf("\n\n========== %s =========\n\n", funcString)
	}
	// loop through elements
	for eidx, docEle := range dda.DocElements {
		if dda.Debug {
			//fmt.Printf("\n%s tag = %s\n", funcString, docEle.Tag)
		}
		// init doc element markdown text
		htmlText := docEle.Html
		mdText := ""
		tag := docEle.Tag
		dda.Debug = false
		// begin switch
		switch tag {

		case "link":
			if dda.Debug {
				fmt.Printf("\n\n=====================\n%s CASE: tag = %s\n", funcString, tag)
			}
			//
			res, _ := reAttStrings(tag, []string{"rel", "href"})
			reAtt := regexp.MustCompile(res.AttString)
			match := reAtt.FindStringSubmatch(htmlText)
			if dda.Debug {
				fmt.Printf("%s len(match) = %d\n", funcString, len(match))
				for idx, submatch := range match {
					fmt.Printf("%s submatch %d:\n--------\n%s\n--------\n", funcString, idx, submatch)
				}
			}
			// logic
			if match[1] != "canonical" {
				continue
			}
			docEle.Markdown = fmt.Sprintf("[canonical](%s)", match[2])
			if dda.Debug {
				fmt.Printf("%s Found Canonical Link: %s\n", funcString, docEle.Markdown)
			}

		case "a":
			dda.Debug = true
			if dda.Debug {
				fmt.Printf("\n\n=====================\n%s CASE: tag = %s\n", funcString, tag)
			}
			//res, _ := reAttStrings(tag, []string{"href"})
			reString := `(?i)<a\b[^>]*href="([^"]*)"[^>]*>([^<]*?)</a>`
			reFin := regexp.MustCompile(reString)
			//reFin := regexp.MustCompile(res.AttPairString)
			match := reFin.FindStringSubmatch(htmlText)
			// reporting
			if dda.Debug {
				fmt.Printf("%s htmlText:\n--------%s-------\n, len(match) = %d, regex = %s\n", funcString, htmlText, len(match), reString)
				for idx, submatch := range match {
					fmt.Printf("%s submatch %d:\n--------\n%s\n--------\n", funcString, idx, submatch)
				}
			}
			// logic
			docEle.Markdown = fmt.Sprintf("[%s](%s)", strings.ReplaceAll(match[2], "\n", ""), match[1])
			// report
			if dda.Debug {
				fmt.Printf("%s tag: %s -- mdText:\n------\n%s\n--------\n", funcString, tag, docEle.Markdown)
			}

		case "h1", "h2", "h3", "h4", "h5", "h6":
			if dda.Debug {
				fmt.Printf("\n\n=====================\n%s CASE: tag = %s\n", funcString, tag)
			}
			// get header level
			reHead := regexp.MustCompile(`([0-9]+)`)
			headMatch := reHead.FindStringSubmatch(tag)
			headNum, _ := strconv.Atoi(headMatch[1])
			if dda.Debug {
				fmt.Printf("%s headNum: %d\n", funcString, headNum)
			}
			//
			res, _ := reTagStrings(tag)
			reTag := regexp.MustCompile(res.PairString)
			match := reTag.FindStringSubmatch(htmlText)
			// reporting
			if dda.Debug {
				fmt.Printf("%s len(match) = %d\n", funcString, len(match))
				for idx, submatch := range match {
					fmt.Printf("%s submatch %d:\n--------\n%s\n--------\n", funcString, idx, submatch)
				}
			}
			// logic
			mdText, _ = htmlRemoveEmptyLines(match[2])
			var sb strings.Builder
			sb.WriteString("\n")
			for idx := 1; idx <= headNum; idx++ {
				sb.WriteString("#")
			}
			sb.WriteString(fmt.Sprintf(" %s", mdText))
			docEle.Markdown = sb.String()
			if dda.Debug {
				fmt.Printf("%s tag: %s -- mdText:\n------\n%s--------\n", funcString, tag, docEle.Markdown)
			}

		case "p", "span":
			if tag == "span" {
				//dda.Debug = true
			}
			if dda.Debug {
				fmt.Printf("\n\n=====================\n%s CASE: tag = %s\n", funcString, tag)
			}
			res, _ := reTagStrings(tag)
			reTag := regexp.MustCompile(res.PairString)
			match := reTag.FindStringSubmatch(htmlText)
			// reporting
			if dda.Debug {
				fmt.Printf("%s len(match) = %d\n", funcString, len(match))
				for idx, submatch := range match {
					fmt.Printf("%s submatch %d:\n--------\n%s\n--------\n", funcString, idx, submatch)
				}
			}
			// logic
			docEle.Markdown, _ = htmlRemoveEmptyLines(match[2])
			if dda.Debug {
				fmt.Printf("%s tag: %s -- mdText:\n------\n%s--------\n", funcString, tag, mdText)
			}

		case "ul":
			if dda.Debug {
				fmt.Printf("\n\n=====================\n%s CASE: tag = %s\n", funcString, tag)
			}
			res, _ := reTagStrings("li")
			reTag := regexp.MustCompile(res.PairString)
			matches := reTag.FindAllStringSubmatch(htmlText, -1)
			if dda.Debug {
				fmt.Printf("%s len(matches) = %d\n", funcString, len(matches))
			}
			var sb strings.Builder
			for midx, match := range matches {
				if dda.Debug {
					fmt.Printf("%s midx = %d | len(match) = %d\n", funcString, midx, len(match))
				}
				// reporting
				if dda.Debug {
					for idx, submatch := range match {
						fmt.Printf("  %s submatch %d:\n--------\n%s\n--------\n", funcString, idx, submatch)
					}
				}
				// logic
				finalText := fmt.Sprintf("-   %s", match[2])
				sb.WriteString(finalText)
				if dda.Debug {
					fmt.Printf("%s tag: %s -- mdText:\n------\n%s--------\n", funcString, tag, sb.String())
				}
			} // END FOR matches
			docEle.Markdown = sb.String()

		default:
			dda.Debug = true
			if dda.Debug {
				fmt.Printf("%s default case for eidx = %d, tag = %s\n", funcString, eidx, tag)
			}
		} // END SWITCH

		//reMd := regexp.MustCompile(docEle.Marker)
		dda.Markdown = strings.ReplaceAll(dda.Markdown, docEle.Marker, docEle.Markdown)
		// finialize doc element

	} // END FOR
	return nil
}

// ======================================== OLD CODE ====================================
