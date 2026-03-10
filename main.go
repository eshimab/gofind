// vim: ts=2 sts=2 sw=2 et

package main

import (
	"fmt"
	"log"
	"os"
	"regexp"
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

func main() {
	inputFile := "/Users/eshim/projects/gofind/pages/curl_0_target.html"
	styleFile := "/Users/eshim/projects/gofind/pages/curl_2_style.html"

	content, err := os.ReadFile(inputFile)
	if err != nil {
		log.Fatalf("Error reading input file: %v", err)
	}

	// First, get raw clean text to categorize
	htmlText, err := htmlStripStyle(string(content))
	//htmlText, htmlHrefs, err := htmlGetRefs(htmlText)
	//htmlText, htmlLinks, err := htmlGetLinks(htmlText)
	htmlText, _, err = htmlStripTags(htmlText)

	// Text Finding
	htmlText, textElements, err := htmlGetKeyTags(htmlText)

	err = os.WriteFile(styleFile, []byte(htmlText), 0644)
	if err != nil {
		log.Fatalf("Error writing output file: %v", err)
	}

	fmt.Println("Printing available headerStrings\n")
	for _, textElement := range textElements {
		//fmt.Printf("\n\n================\nidx = %d\n\nHeader:\n--------\n%s\n", idx, docElement.Header[0])
		switch textElement.Tag {
		case "h1", "h2", "h3", "h4", "h5", "h6":
			fmt.Printf("\n=========== %s ==========\n", textElement.Text)
			fmt.Printf("\n%s\n", textElement.Raw)
		default:
			fmt.Printf("\n%s\n", textElement.Raw)
			//for _, textPart := range docElement.TextParts {
			//fmt.Printf("%s - %s\n%s\n", textPart.Type, textPart.Raw, textPart.Text)
			//}
		}
	}

	fmt.Printf("\nProcessed %s and wrote structured results to %s\n", inputFile, styleFile)
}

type htmlStructure struct {
	Head string `json:"html_head"`
	Body string `json:"html_body"`
}

type htmlSection struct {
	Title string `json:"html_sec_title"`
	Level int    `json:"html_sec_level"`
	Text  string `json:"html_sec_text"`
}

type DocumentElement struct {
	Header      []string
	HeaderBlock [][]string
	Block       [][]string
	BlockText   [][]string
	TextParts   []TextElement
}

type TextElement struct {
	Tag  string
	Text string
	Raw  string
}

func htmlGetKeyTags(html string) (string, []TextElement, error) {
	var textElements []TextElement

	reDocElements := regexp.MustCompile(`(?si)<([a-z0-9-]+)[^>]*>(.*?)</([a-z0-9-]+)>`)
	blockParsed := reDocElements.FindAllStringSubmatch(html, -1)
	//if len(blockParsed) == 0 && strings.TrimSpace(blockText) != "" {
	//blockParsed = [][]string{{blockText, blockText, blockText, blockText}}
	//}
	for _, match := range blockParsed {
		openingTag := match[1]
		innerContent := match[2]
		closingTag := match[3]
		var textElement TextElement
		if openingTag == closingTag {
			switch openingTag {
			case "p", "ul", "ol", "li", "a", "link", "img", "title", "h1", "h2", "h3", "h4", "h5", "h6":
				textElement.Tag = openingTag
				textElement.Raw = match[0]
				textElement.Text = innerContent
				//html = strings.Replace(html, textElement.Raw, "", 1)
				fmt.Printf("\n%s\n", textElement.Raw)
			default:
				//fmt.Println("hello")
			}
			textElements = append(textElements, textElement)
		}
	}

	return html, textElements, nil
}

func htmlGetSection(html string) (string, []DocumentElement, error) {
	//var sectionStrings []string
	reHead := regexp.MustCompile(`(?s)(<head>.*</head>)`)
	headMatch := reHead.FindAllStringSubmatch(html, -1)
	headString := headMatch[0][1]
	fmt.Println(headString)

	reHeaders := regexp.MustCompile(`(?si)<(h[1-6])[^>]*>(.*?)</h[1-6]>`)
	headersAll := reHeaders.FindAllStringSubmatch(html, -1)

	var docElements []DocumentElement
	//var headerBlocks []string
	//var headerObj [][]string
	//var blockObj [][]string
	for idx := -1; idx < len(headersAll); idx++ {
		var docElement DocumentElement
		var headerString string
		var nextHeader string
		var sb strings.Builder
		var textElement TextElement
		// starting header
		if idx == -1 {
			headerString = `<body>`
			headerObj := []string{headerString, "text"}
			docElement.Header = headerObj
			textElement.Tag = headerString
		} else {
			headerString = headersAll[idx][0]
			docElement.Header = headersAll[idx]
			textElement.Tag = headersAll[idx][1]
			textElement.Text = headersAll[idx][2]
		}
		docElement.TextParts = append(docElement.TextParts, textElement)
		// next header
		if idx == len(headersAll)-1 {
			nextHeader = `</body>`
		} else {
			nextHeader = headersAll[idx+1][0]
		}
		// make string
		sb.WriteString(`(?s)`)
		sb.WriteString(headerString)
		sb.WriteString(`(.*)`)
		sb.WriteString(nextHeader)
		reHeader := regexp.MustCompile(sb.String())
		headerBlock := reHeader.FindAllStringSubmatch(html, -1)
		docElement.HeaderBlock = headerBlock

		//headerObj = append(headerObj, headerBlock)
		var blockParts []string
		//matches := reNoTagText.FindStringSubmatch(headerBlock[0][1])
		//if len(matches) > 1 {
		//content := strings.TrimSpace(matches[1]) // "Full-time, Monday-Friday..."
		//blockParts = strings.Split(headerBlock[0][1], content)
		//} else {
		blockParts = append(blockParts, headerBlock[0][1])
		//}

		reDocElements := regexp.MustCompile(`(?si)<([a-z0-9-]+)[^>]*>(.*?)</([a-z0-9-]+)>`)
		for _, blockText := range blockParts {
			fmt.Printf("\n---------\n%s\n\n", blockText)
			blockParsed := reDocElements.FindAllStringSubmatch(blockText, -1)
			if len(blockParsed) == 0 && strings.TrimSpace(blockText) != "" {
				blockParsed = [][]string{{blockText, blockText, blockText, blockText}}
			}
			docElement.Block = blockParsed
			for _, match := range blockParsed {
				openingTag := match[1]
				innerContent := match[2]
				closingTag := match[3]
				if openingTag == closingTag {
					switch openingTag {
					case "p", "li", "a", "link", "img", "title", "h1", "h2", "h3", "h4", "h5", "h6":
						var textElement TextElement
						textElement.Tag = openingTag
						textElement.Raw = match[0]
						textElement.Text = innerContent
						docElement.TextParts = append(docElement.TextParts, textElement)
						docElement.BlockText = append(docElement.BlockText, match)
					default:
						fmt.Println("hello")
					}
				}
			}
		}

		docElements = append(docElements, docElement)
		//blockObj = append(blockObj, blockParsed)
	}

	return html, docElements, nil
}

type stripPattern struct {
	regex string
	repl  string
}

type HtmlLink struct {
	LinkUrl  string `json:"link_url"`
	LinkType string `json:"link_type"`
}

func reRemoveEmptyLines(html string) (string, error) {
	reEmptyLine := regexp.MustCompile(`(?m)^\s*$\n?`)
	html = reEmptyLine.ReplaceAllString(html, "")
	return html, nil
}

func htmlGetTags(html string) (map[string]struct{}, error) {
	// get html tag text
	reTagKeys := regexp.MustCompile(`<([a-z0-9-]+)[^>]*>`)
	tagKeyMatches := reTagKeys.FindAllStringSubmatch(html, -1)
	tagKeys := make(map[string]struct{})
	for _, match := range tagKeyMatches {
		tag := match[1]
		_, exists := tagKeys[tag]
		if exists {
			continue
		}
		//fmt.Println("tag = " + tag)
		tagKeys[tag] = struct{}{}
	}

	return tagKeys, nil
}

func htmlStripTags(html string) (string, []string, error) {

	tagKeys, _ := htmlGetTags(html)

	for tag := range tagKeys {
		var sb strings.Builder
		sb.WriteString(`<`)
		sb.WriteString(tag)
		sb.WriteString(`></`)
		sb.WriteString(tag)
		sb.WriteString(`>`)
		re := regexp.MustCompile(sb.String())
		html = re.ReplaceAllString(html, "")
	}

	// remove divs
	reDivs := regexp.MustCompile(`<[/]*div>`)
	html = reDivs.ReplaceAllString(html, "")
	// remove comments
	reComments := regexp.MustCompile(`<!-[^>]*>`)
	html = reComments.ReplaceAllString(html, "")
	// remove mats
	reMats := regexp.MustCompile(`<[/]*mat[^>]*>`)
	html = reMats.ReplaceAllString(html, "")

	var tagStrings []string
	regpat := []string{
		`(?i)<meta\s+[^>]*>`,
	}
	for _, pat := range regpat {
		re := regexp.MustCompile(pat)
		matches := re.FindAllStringSubmatch(html, -1)
		for _, match := range matches {
			tagStrings = append(tagStrings, match[0])
		}
		html = re.ReplaceAllString(html, "")
	}

	return html, tagStrings, nil
}

func htmlGetLinks(html string) (string, []HtmlLink, error) {
	var htmlLinks []HtmlLink
	pattern := `(?i)<link\s+[^>]*rel="([^"]*)"[^>]*href="([^"]*)"[^>]*>`
	reLink := regexp.MustCompile(pattern)
	matches := reLink.FindAllStringSubmatch(html, -1)
	for _, match := range matches {
		typeString := match[1]
		urlString := match[2]
		htmllink := HtmlLink{
			LinkUrl:  urlString,
			LinkType: typeString,
		}
		htmlLinks = append(htmlLinks, htmllink)
	}
	html = reLink.ReplaceAllString(html, "")

	return html, htmlLinks, nil
}

type HtmlHref struct {
	HrefUrl  string `json:"href_url"`
	HrefText string `json:"href_text"`
}

func htmlGetRefs(html string) (string, []HtmlHref, error) {

	var htmlHrefs []HtmlHref
	pattern := `(?i)<a\s+[^>]*href="([^"]*)"[^>]*>(.*?)</a>`
	reHref := regexp.MustCompile(pattern)
	reSocials := regexp.MustCompile(`(?i)facebook|instagram|linkedin`)

	matches := reHref.FindAllStringSubmatch(html, -1) // -1 means find all
	urlStrings := make(map[string]struct{})
	for _, match := range matches {
		//
		urlString := match[1]
		_, exists := urlStrings[urlString]
		if exists {
			continue
		}
		if strings.HasPrefix(urlString, "mailto:?") {
			continue
		}
		if reSocials.MatchString(urlString) {
			continue
		}
		if !strings.Contains(urlString, "http") {
			continue
		}

		// add to map
		urlStrings[urlString] = struct{}{}
		// fix link text
		linkText := match[2]
		reGetFilename := regexp.MustCompile(`(?i)<img\s+[^>]*src="(?:.*?/)?([^/"]+)"`)
		if strings.HasPrefix(linkText, "<img") {
			reList := reGetFilename.FindStringSubmatch(linkText)
			linkText = reList[1]
		}
		reStripTags := regexp.MustCompile(`<[^>]*>`)
		linkText = reStripTags.ReplaceAllString(linkText, "")
		// store
		hreflink := HtmlHref{
			HrefUrl:  urlString,
			HrefText: linkText,
		}
		htmlHrefs = append(htmlHrefs, hreflink)
	}
	// delete
	html = reHref.ReplaceAllString(html, "")

	return html, htmlHrefs, nil
}

func htmlStripStyle(html string) (string, error) {

	patterns := []string{
		`(?si)<script.*?>.*?</script>`,
		`(?si)<style.*?>.*?</style>`,
		`@font-face{.*?}`,
		`<mat-icon.*?>`,
		`mat.*?=`,
	}

	for _, pat := range patterns {
		re := regexp.MustCompile(pat)
		html = re.ReplaceAllString(html, "")
	}

	angularAtts := []string{
		`\s?mat[a-z-]+="[^"]*"`,
		`\s?ng-[a-z-]+="[^"]*"`,
		`\s?_ng[0-9a-z-]+="[^"]*"`,
		`\s?aria[0-9a-z-]+="[^"]*"`,
		`\s?panelclass="[^"]*"`,
		`\s?menuclass="[^"]*"`,
		`\s?overlaptrigger="[^"]*"`,
		`\s?tabindex="[^"]*"`,
		`\s?fonticon="[^"]*"`,
		`\s?class="[^"]*"`,
		`\s?role="[^"]*"`,
		`\s?fitcontent="[^"]*"`,
		`\s?size="[^"]*"`,
		`\s?icon="[^"]*"`,
		`\s?triggertext="[^"]*"`,
	}
	for _, att := range angularAtts {
		re := regexp.MustCompile(att)
		html = re.ReplaceAllString(html, "")
	}

	return html, nil
}

// htmlToMarkdown (`function`) converts specific HTML elements to Markdown
func htmlToMarkdown(html string) string {

	reH2 := regexp.MustCompile(`(?i)<h2[^>]*>(.*?)</h2>`)
	html = reH2.ReplaceAllString(html, "\n## $1\n")

	reLi := regexp.MustCompile(`(?i)<li[^>]*>(.*?)</li>`)
	html = reLi.ReplaceAllString(html, "\n- $1\n")

	// Specifically capture paragraph content if needed, but stripping tags works
	reTags := regexp.MustCompile(`<[^>]*>`)
	text := reTags.ReplaceAllString(html, "\n")

	var cleaned []string
	lines := strings.Split(text, "\n")
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed != "" {
			cleaned = append(cleaned, trimmed)
		}
	}
	return strings.Join(cleaned, "\n")
}

// categorizeContent (`function`) extracts target data from Markdown lines
func categorizeContent(lines []string) JobData {
	var data JobData
	var currentHeader string
	var descParts []string

	if len(lines) > 0 {
		data.Title = lines[0]
	}

	// Flag to skip boilerplate text until we find the actual content
	contentStarted := false

	for i := 1; i < len(lines); i++ {
		trimmed := strings.TrimSpace(lines[i])
		headerMatch := strings.TrimPrefix(trimmed, "## ")

		switch headerMatch {
		case "Hours", "Location", "Pay", "Responsibilities", "Qualifications":
			currentHeader = headerMatch
			contentStarted = true
			continue
		}

		if currentHeader == "" {
			// If we haven't hit a header yet, but we found a long paragraph,
			// it's likely the job description.
			if !contentStarted && len(trimmed) > 50 {
				descParts = append(descParts, trimmed)
			}
			continue
		}

		switch currentHeader {
		case "Hours":
			data.Hours = trimmed
			currentHeader = ""
		case "Location":
			data.Location = trimmed
			currentHeader = ""
		case "Pay":
			data.Pay = trimmed
			currentHeader = ""
		case "Responsibilities":
			val := strings.TrimPrefix(trimmed, "- ")
			data.Responsibilities = append(data.Responsibilities, val)
		case "Qualifications":
			val := strings.TrimPrefix(trimmed, "- ")
			data.Qualifications = append(data.Qualifications, val)
		}
	}

	data.Description = strings.Join(descParts, " ")
	return data
}
