package dschema

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestDdhInit(t *testing.T) {
	// define expected
	var TargetTags = []string{"html", "p", "li", `a`, `link`, `img`, "title", "h1", "h2", "h3", "h4", "h5", "h6", "head", "body", "ol", "ul", "span"}
	//var TargetAtts = []string{"rel", "href"}
	funcString := "TestDdhInit():"
	// Define the "table" (slice of anonymous structs)
	tests := []struct {
		name          string   // Description of the test case
		expTargetTags []string // Expected field (e.g., OpenString)
	}{
		{"DDH Init", TargetTags},
	}
	// ===== Begin Test Loop ======
	for _, tt := range tests {
		// Syntactic sugar: t.Run creates a grouped subtest
		t.Run(tt.name, func(t *testing.T) {
			// ======= Init =======
			ddh := &DocDataHtml{}
			// ======= Test Func ======
			err := ddh.Init()
			if err != nil {
				//log.Printf("%s test %s failed with error: %v", funcString, tt.name, err)
				t.Fatalf("%s unexpected error: %v", funcString, err)
			}

		})
	}
}

func TestDivs(t *testing.T) {
	funcString := "TestDivs():"
	tests := []struct {
		name     string
		fixture  string
		expected string
	}{
		{"divOne", "test_div.html", "output"},
	}
	//
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Load the file from the testdata directory
			path := filepath.Join("testdata", tt.fixture)
			content, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("%s could not read fixture %s: %v", funcString, tt.fixture, err)
			}
			ddh := &DocDataHtml{Html: string(content)}

			err = ddh.Init()
			if err != nil {
				t.Errorf("Init failed with: %v", err)
			}

			for _, htel := range ddh.MainElements {
				fmt.Printf("\n\n=================== %s =====================\n\n", htel.Tag)

				err = htel.FindTag(ddh.Html)
				if err != nil {
					t.Errorf("StripStyle failed with: %v", err)
				}

				err = htel.ParseElements()
				if err != nil {
					t.Errorf("failed for parse elements")
				}

				for _, dcel := range htel.DocElements {
					fmt.Printf("\n--------------- DocEle %d Tag: %s Content: ---------------------\n", dcel.Sequence, htel.Tag)
					//fmt.Printf("\n%s\n", dcel.Raw)
					for dtype := range dcel.Content {
						fmt.Printf("\n--------------- %s ---------------------\n", dtype)
						text := dcel.Content[dtype]
						for idx, txt := range text {
							fmt.Printf("%s %d: %s\n", dtype, idx, txt)
						}
					}
				}
			}

			if err != nil {
				t.Errorf("Replace failed with: %v", err)
			}

			if err != nil {
				t.Errorf("GetAllTags failed with: %v", err)
			}

			//err = ddh.GetAllTags()
			//if err != nil {
			//t.Errorf("Replace failed with: %v", err)
			//}

		})
	}

}
