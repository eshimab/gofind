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

func (dda *DocDataAll) saveFile(filename string) error {
	var fileNumString string
	if dda.Filenum < 10 {
		fileNumString = fmt.Sprintf("0%d", dda.Filenum)
	} else {
		fileNumString = strconv.Itoa(dda.Filenum)
	}
	filepath := dda.FileDir + "curl_" + fileNumString + "_" + filename + ".html"
	err := os.WriteFile(filepath, []byte(fmt.Sprintf("%s", dda.Html)), 0644)
	if err != nil {
		log.Printf("\nFailed to save: %s\n", filepath)
	} else {
		fmt.Printf("\nSuccessful save: %s\n", filepath)
	}
	dda.Filenum++
	return err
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

func htmlRemoveEmptyLines(html string) (string, error) {
	reEmptyLine := regexp.MustCompile(`(?m)^\s*$\n?`)
	html = reEmptyLine.ReplaceAllString(html, "")
	return html, nil
}

func (dda *DocDataAll) htmlStripStyle() error {
	tags := []string{`script`, `style`}
	replaceString := "<!---->"
	for _, tag := range tags {
		res, _ := reTagStrings(tag)
		reStrip := regexp.MustCompile(res.PairString)
		dda.Html = reStrip.ReplaceAllString(dda.Html, replaceString)
	}
	dda.Html, _ = htmlRemoveEmptyLines(dda.Html)
	return nil
}

func (dda *DocDataAll) htmlAddLineBreaks() error {
	dda.Html = strings.ReplaceAll(dda.Html, "<", "\n<")
	dda.Html = strings.ReplaceAll(dda.Html, ">", ">\n")
	dda.Html, _ = htmlRemoveEmptyLines(dda.Html)
	return nil
}

func (dda *DocDataAll) htmlReplaceTextTags() error {
	// replace text format tags
	replaceTags := []string{"em", "br", "b"}
	replaceStrings := []string{"*", "\n", "**"}
	for idx, tag := range replaceTags {
		tagOpenString := fmt.Sprintf("<%s>", tag)
		tagCloseString := fmt.Sprintf("</%s>", tag)
		replaceString := replaceStrings[idx]
		dda.Html = strings.ReplaceAll(dda.Html, tagOpenString, replaceString)
		dda.Html = strings.ReplaceAll(dda.Html, tagCloseString, replaceString)
	}
	return nil
}

func (dda *DocDataAll) htmlGetUniqueTags() error {
	funcString := "htmlGetUniqueTags():"
	if dda.Debug {
		fmt.Printf("\n\n========== %s =========\n\n", funcString)
	}
	reOpenTag := regexp.MustCompile(`<([a-z0-9-"]+)\b[^>]*?>`)
	openTagMatches := reOpenTag.FindAllStringSubmatch(dda.Html, -1)
	for _, tagPair := range openTagMatches {
		tag := strings.ReplaceAll(tagPair[1], " ", "")
		if dda.Debug {
			//fmt.Printf("%s tag: --%s--\n", funcString, tag)
		}
		// check existence
		_, tarExists := dda.TargetTags[tag]
		_, locExists := dda.LocalTags[tag]
		_, allExists := dda.AllTags[tag]
		if dda.Debug {
			//fmt.Printf("%s tarExists = %v | locExists = %v | allExists = %v\n", funcString, tarExists, locExists, allExists)
		}
		if tarExists && !locExists {
			if dda.Debug {
				fmt.Printf("%s adding LocalTag: --%s--\n", funcString, tag)
			}
			dda.LocalTags[tag] = struct{}{}
		}
		if !allExists {
			dda.AllTags[tag] = struct{}{}
			if dda.Debug {
				fmt.Printf("%s adding AllTag: --%s--\n", funcString, tag)
			}
		}
	}
	return nil
}

func (dda *DocDataAll) htmlRemoveAllTags() error {
	funcString := "RemoveAllTags():"
	debugString := ""
	if dda.Debug {
		fmt.Printf("\n\n========== %s =========\n\n", funcString)
	}
	for tag := range dda.AllTags {
		if dda.Debug {
			//fmt.Printf("%s tagStart = --%s--\n", funcString, tagStart)
			if len(debugString) > 0 {
				if tag == debugString {
					fmt.Printf("\n\n===========================   DEBUG FOUND ===============\n")
					fmt.Printf("\n\n%s FOUND TAG: %s\n\n", funcString, tag)
				}
			}
		}
		// get tag regex
		res, _ := reTagStrings(tag)
		openString := res.OpenString
		closeString := res.CloseString
		emptyString := res.EmptyString
		// init regex
		reOpen := regexp.MustCompile(openString)
		reEmpty := regexp.MustCompile(emptyString)
		reClose := regexp.MustCompile(closeString)
		// remove empty tags
		emptyMatches := reEmpty.FindAllStringSubmatch(dda.Html, -1)
		if dda.Debug && len(emptyMatches) > 0 {
			fmt.Printf("%s Found %d EmptyTag  matches for %s\n", funcString, len(emptyMatches), emptyString)
			for _, match := range emptyMatches {
				fmt.Printf("%s emptyMatch:\n%s\n", funcString, match[0])
			}
		}
		dda.Html = reEmpty.ReplaceAllString(dda.Html, `<!---->`)
		// keep target tags
		_, exists := dda.TargetTags[tag]
		if exists {
			if dda.Debug {
				//fmt.Printf("%s Skipping: tag: -%s- openTag: %s | closeTag: %s\n", funcString, tag, openString, closeString)
			}
			continue
		}
		// replace tags othewise
		if dda.Debug {
			fmt.Printf("%s Removing: tag: -%s- openTag: %s | closeTag: %s\n", funcString, tag, openString, closeString)
			if len(debugString) > 0 {
				if tag == debugString {
					fmt.Printf("\n\n===========================   DEBUG OVER ===============\n\n")
					//fmt.Printf("\n\n%s FOUND TAG: %s\n\n", funcString, tagStart)
				}
			}
		}
		dda.Html = reOpen.ReplaceAllString(dda.Html, `<!---->`)
		dda.Html = reClose.ReplaceAllString(dda.Html, `<!---->`)
		dda.Html = fmt.Sprintf("%s", dda.Html)
		if dda.Debug {
			//for _, pair := range pairMatchesAll {
			//fmt.Printf("%s: pairStringRaw: %s\n",funcString, pair[0])
			//}
		}
	}
	// remove empty lines
	dda.Html = strings.ReplaceAll(dda.Html, "<!---->", "\n")
	dda.Html, _ = htmlRemoveEmptyLines(dda.Html)
	return nil
}

func (dda *DocDataAll) htmlTagRawText() error {
	funcString := "TagRawText():"
	// add <p> to raw text
	reString := `(?m)(</[^>]*\b>)\s*([^<]+)\s*(<)`
	reRawText := regexp.MustCompile(reString)
	//reRawText := regexp.MustCompile(`(?m)(^[^<]*\b)`)
	rawMatches := reRawText.FindAllStringSubmatch(dda.Html, -1)
	for _, match := range rawMatches {
		matchString := match[2]
		if len(strings.ReplaceAll(matchString, "\n", "")) == 0 {
			continue
		}
		replaceString := fmt.Sprintf("<p>\n%s</p>\n", match[2])
		if dda.Debug {
			fmt.Printf("%s openTag = %s, closeTag = %s\n", funcString, match[1], match[3])
			fmt.Printf("%s found RawText:\n-------\n%s\n-------\nreplaceString:\n%s\n\n", funcString, match[2], replaceString)
		}
		dda.Html = strings.ReplaceAll(dda.Html, match[2], replaceString)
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

type DocumentElement struct {
	Tag      string
	Marker   string
	Html     string
	Markdown string
}

type RegexStrings struct {
	Prepend       string
	OpenString    string
	CloseString   string
	PairString    string
	EmptyString   string
	AttString     string
	AttPairString string
}

func reTagStrings(tag string) (RegexStrings, error) {
	res := RegexStrings{
		Prepend: `(?si)`,
	}
	tag = strings.ReplaceAll(tag, " ", "")
	var sb strings.Builder
	// open tag
	sb.WriteString(`(<`)
	sb.WriteString(tag)
	sb.WriteString(`\b[^>]*>)`)
	res.OpenString = sb.String()
	sb.Reset()
	// close tag
	res.CloseString = fmt.Sprintf("(</%s>)", tag)
	// pair string
	sb.WriteString(res.Prepend)
	sb.WriteString(res.OpenString)
	sb.WriteString(`(.*?)`)
	sb.WriteString(res.CloseString)
	res.PairString = sb.String()
	sb.Reset()
	// empty tag
	sb.WriteString(res.Prepend)
	sb.WriteString(res.OpenString)
	sb.WriteString(`\n`)
	sb.WriteString(res.CloseString)
	res.EmptyString = sb.String()
	sb.Reset()
	// attribute string
	return res, nil
}

func (dda *DocDataAll) htmlSetMarkers() error {
	funcString := "htmlSetMarkers():"
	fmt.Printf("\n\n================= %s ===================\n\n", funcString)
	//pairTags := make(map[string]struct{})
	for tag := range dda.LocalTags {
		switch tag {
		case "html", "head", "body", "li":
			continue
		default:
			res, _ := reTagStrings(tag)
			// paired tags
			pairString := res.PairString
			if dda.Debug {
				fmt.Printf("%s rePattern = %s\n", funcString, pairString)
			}
			rePairs := regexp.MustCompile(pairString)
			matches := rePairs.FindAllStringSubmatch(dda.Html, -1)
			if dda.Debug {
				fmt.Printf("%s len(matches) = %s\n", funcString, strconv.Itoa(len(matches)))
			}
			// solo open tags like <link>
			if len(matches) == 0 {
				openString := res.OpenString
				reOpenMatches := regexp.MustCompile(openString)
				matches = reOpenMatches.FindAllStringSubmatch(dda.Html, -1)
				if dda.Debug {
					fmt.Printf("%s num matches for pattern %s : %d\n", funcString, openString, len(matches))
				}
			}
			// replace text
			listNum := 1
			for _, match := range matches {
				docElement := DocumentElement{}
				if dda.Debug {
					fmt.Printf("%s  tag = --%s--\n", funcString, tag)
					fmt.Printf("%s  pattern = %s\n", funcString, pairString)
				}
				markerString := fmt.Sprintf("<!--[[%s_%d]]-->", tag, listNum)
				if dda.Debug {
					fmt.Printf("\n%s markerString = %s\n\n", funcString, markerString)
				}
				// assign and update
				listNum++
				docElement.Tag = tag
				docElement.Html = match[0]
				docElement.Marker = markerString
				dda.Html = strings.ReplaceAll(dda.Html, match[0], markerString)
				dda.DocElements = append(dda.DocElements, docElement)
			}
		}
	}
	// prepare for markdown step
	dda.Markdown = dda.Html
	return nil
}

func reAttStrings(tag string, atts []string) (RegexStrings, error) {
	res, err := reTagStrings(tag)
	var sb strings.Builder
	sb.WriteString(`(?i)<`)
	sb.WriteString(tag)
	sb.WriteString(`\b[^>]*`)
	for _, att := range atts {
		sb.WriteString(att)
		sb.WriteString(`="([^"]*)"[^>]*`)
	}
	sb.WriteString(`>`)
	res.AttString = sb.String()
	sb.WriteString(`([^>]*?)</`)
	sb.WriteString(tag)
	sb.WriteString(`>`)
	res.AttPairString = sb.String()
	return res, err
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
