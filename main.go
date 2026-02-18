package main

import (
	"bytes"
	"encoding/xml"
	"flag"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// ENEXNote represents a single note in ENEX format
type ENEXNote struct {
	XMLName xml.Name `xml:"note"`
	Title   string   `xml:"title"`
	Created string   `xml:"created"`
	Updated string   `xml:"updated"`
	Content string   `xml:"content"`
}

// ENEXExport represents the root ENEX export structure
type ENEXExport struct {
	XMLName xml.Name   `xml:"en-export"`
	Version string     `xml:"version,attr"`
	Notes   []ENEXNote `xml:"note"`
}

func main() {
	inputDir := flag.String("input", ".", "Input directory containing HTML files")
	outputDir := flag.String("output", "./enex", "Output directory for ENEX files")
	flag.Parse()

	// Create output directory if it doesn't exist
	if err := os.MkdirAll(*outputDir, 0755); err != nil {
		log.Fatalf("Failed to create output directory: %v", err)
	}

	fmt.Printf("Converting HTML files from: %s\n", *inputDir)
	fmt.Printf("Output directory: %s\n\n", *outputDir)

	// Counter for organizing files into subdirectories
	fileCount := 0

	// Walk through input directory recursively
	err := filepath.Walk(*inputDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Skip directories
		if info.IsDir() {
			return nil
		}

		// Process HTML files
		if strings.ToLower(filepath.Ext(path)) == ".html" {
			if err := processHTMLFile(path, *outputDir, fileCount); err != nil {
				return err
			}
			fileCount++
		}

		return nil
	})

	if err != nil {
		log.Fatalf("Error walking directory: %v", err)
	}

	fmt.Printf("\nConversion complete! Processed %d files.\n", fileCount)
}

func processHTMLFile(htmlPath, outputDir string, fileCount int) error {
	// Read HTML file
	content, err := ioutil.ReadFile(htmlPath)
	if err != nil {
		return fmt.Errorf("failed to read %s: %v", htmlPath, err)
	}

	// Get the base filename without extension
	baseName := filepath.Base(htmlPath)
	fileNameWithoutExt := strings.TrimSuffix(baseName, filepath.Ext(baseName))

	// Extract title from HTML or use filename
	title := extractTitle(string(content), fileNameWithoutExt)

	// Create ENEX note
	now := time.Now().UTC().Format("20060102T150405Z")

	// Calculate subdirectory based on file count (100 files per directory)
	subDirNum := (fileCount / 100) + 1
	subDirName := fmt.Sprintf("%03d", subDirNum)
	subDirPath := filepath.Join(outputDir, subDirName)

	// Create subdirectory if it doesn't exist
	if err := os.MkdirAll(subDirPath, 0755); err != nil {
		return fmt.Errorf("failed to create subdirectory %s: %v", subDirPath, err)
	}

	// Generate output filename
	outputFileName := fileNameWithoutExt + ".enex"
	outputPath := filepath.Join(subDirPath, outputFileName)

	// Escape title for XML
	escapedTitle := escapeXML(title)

	// Extract body content from HTML if present, otherwise use whole content
	bodyContent := extractBodyContent(string(content))

	// Create proper Evernote note content with en-note wrapper
	contentXML := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE en-note SYSTEM "http://xml.evernote.com/pub/en-note-clip.dtd">
<en-note>
%s
</en-note>
`, bodyContent)

	// Wrap in CDATA for the ENEX format
	contentBlock := fmt.Sprintf("<content><![CDATA[%s]]></content>", contentXML)

	fullXML := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE en-export SYSTEM "http://xml.evernote.com/pub/evernote-export3.dtd">
<en-export version="7">
  <note>
    <title>%s</title>
    <created>%s</created>
    <updated>%s</updated>
    %s
  </note>
</en-export>
`, escapedTitle, now, now, contentBlock)

	// Write to ENEX file
	if err := ioutil.WriteFile(outputPath, []byte(fullXML), 0644); err != nil {
		return fmt.Errorf("failed to write %s: %v", outputPath, err)
	}

	fmt.Printf("✓ Converted: %s -> %s/%s\n", htmlPath, subDirName, outputFileName)
	return nil
}

func extractTitle(htmlContent, defaultTitle string) string {
	// Try to extract title from <title> tag
	start := strings.Index(htmlContent, "<title>")
	if start != -1 {
		start += 7 // length of "<title>"
		end := strings.Index(htmlContent[start:], "</title>")
		if end != -1 {
			title := strings.TrimSpace(htmlContent[start : start+end])
			if title != "" {
				return title
			}
		}
	}

	// Try to extract from <h1> tag
	start = strings.Index(htmlContent, "<h1")
	if start != -1 {
		tagEnd := strings.Index(htmlContent[start:], ">")
		if tagEnd != -1 {
			contentStart := start + tagEnd + 1
			contentEnd := strings.Index(htmlContent[contentStart:], "</h1>")
			if contentEnd != -1 {
				// Remove HTML tags from h1 content
				title := stripHTMLTags(htmlContent[contentStart : contentStart+contentEnd])
				title = strings.TrimSpace(title)
				if title != "" {
					return title
				}
			}
		}
	}

	// Fall back to filename
	return defaultTitle
}

func stripHTMLTags(htmlContent string) string {
	result := ""
	inTag := false

	for i := 0; i < len(htmlContent); i++ {
		if htmlContent[i] == '<' {
			inTag = true
		} else if htmlContent[i] == '>' {
			inTag = false
		} else if !inTag {
			result += string(htmlContent[i])
		}
	}

	return result
}

func escapeXML(s string) string {
	var buf bytes.Buffer
	xml.EscapeText(&buf, []byte(s))
	return buf.String()
}

func extractBodyContent(htmlContent string) string {
	// Try to extract content between <body> and </body> tags
	htmlLower := strings.ToLower(htmlContent)
	bodyStart := strings.Index(htmlLower, "<body")
	if bodyStart != -1 {
		// Find the closing > of the body tag
		closeTagIdx := strings.Index(htmlContent[bodyStart:], ">")
		if closeTagIdx != -1 {
			contentStart := bodyStart + closeTagIdx + 1
			bodyEnd := strings.LastIndex(htmlLower, "</body>")
			if bodyEnd != -1 && contentStart < bodyEnd {
				content := strings.TrimSpace(htmlContent[contentStart:bodyEnd])
				// Wrap in a div for proper XHTML structure
				return fmt.Sprintf("<div>%s</div>", content)
			}
		}
	}
	
	// If no body tags found, wrap the whole content in a div
	return fmt.Sprintf("<div>%s</div>", htmlContent)
}