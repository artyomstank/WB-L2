package main

import (
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"golang.org/x/net/html"
)

type Downloader struct {
	baseURL      *url.URL
	maxDepth     int
	outputDir    string
	visited      map[string]bool
	visitedMutex sync.Mutex
	client       *http.Client
	semaphore    chan struct{}
	wg           sync.WaitGroup
}

func NewDownloader(baseURL string, maxDepth int, outputDir string, maxConcurrent int) (*Downloader, error) {
	parsedURL, err := url.Parse(baseURL)
	if err != nil {
		return nil, fmt.Errorf("invalid URL: %v", err)
	}

	return &Downloader{
		baseURL:   parsedURL,
		maxDepth:  maxDepth,
		outputDir: outputDir,
		visited:   make(map[string]bool),
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
		semaphore: make(chan struct{}, maxConcurrent),
	}, nil
}

func (d *Downloader) Download() error {
	if err := os.MkdirAll(d.outputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %v", err)
	}

	d.downloadURL(d.baseURL.String(), 0)
	d.wg.Wait()

	return nil
}

func (d *Downloader) downloadURL(urlStr string, depth int) {
	if depth > d.maxDepth {
		return
	}

	d.visitedMutex.Lock()
	if d.visited[urlStr] {
		d.visitedMutex.Unlock()
		return
	}
	d.visited[urlStr] = true
	d.visitedMutex.Unlock()

	d.wg.Add(1)
	go func() {
		defer d.wg.Done()

		d.semaphore <- struct{}{}
		defer func() { <-d.semaphore }()

		if err := d.processURL(urlStr, depth); err != nil {
			fmt.Fprintf(os.Stderr, "Error processing %s: %v\n", urlStr, err)
		}
	}()
}

func (d *Downloader) processURL(urlStr string, depth int) error {
	parsedURL, err := url.Parse(urlStr)
	if err != nil {
		return err
	}

	if parsedURL.Host != "" && parsedURL.Host != d.baseURL.Host {
		return nil
	}

	if parsedURL.Host == "" {
		parsedURL = d.baseURL.ResolveReference(parsedURL)
	}

	fmt.Printf("Downloading: %s (depth: %d)\n", parsedURL.String(), depth)

	resp, err := d.client.Get(parsedURL.String())
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	content, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	localPath := d.getLocalPath(parsedURL)
	if err := d.saveFile(localPath, content); err != nil {
		return err
	}

	contentType := resp.Header.Get("Content-Type")
	if strings.Contains(contentType, "text/html") {
		links, resources := d.extractLinks(string(content), parsedURL)

		for _, resource := range resources {
			d.downloadURL(resource, depth)
		}

		if depth < d.maxDepth {
			for _, link := range links {
				d.downloadURL(link, depth+1)
			}
		}
	}

	return nil
}

func (d *Downloader) extractLinks(htmlContent string, baseURL *url.URL) ([]string, []string) {
	var links []string
	var resources []string

	doc, err := html.Parse(strings.NewReader(htmlContent))
	if err != nil {
		return links, resources
	}

	var traverse func(*html.Node)
	traverse = func(n *html.Node) {
		if n.Type == html.ElementNode {
			switch n.Data {
			case "a":
				for _, attr := range n.Attr {
					if attr.Key == "href" {
						absURL := d.makeAbsoluteURL(attr.Val, baseURL)
						if absURL != "" && d.isSameDomain(absURL) {
							links = append(links, absURL)
						}
					}
				}
			case "link":
				for _, attr := range n.Attr {
					if attr.Key == "href" {
						absURL := d.makeAbsoluteURL(attr.Val, baseURL)
						if absURL != "" {
							resources = append(resources, absURL)
						}
					}
				}
			case "script":
				for _, attr := range n.Attr {
					if attr.Key == "src" {
						absURL := d.makeAbsoluteURL(attr.Val, baseURL)
						if absURL != "" {
							resources = append(resources, absURL)
						}
					}
				}
			case "img":
				for _, attr := range n.Attr {
					if attr.Key == "src" {
						absURL := d.makeAbsoluteURL(attr.Val, baseURL)
						if absURL != "" {
							resources = append(resources, absURL)
						}
					}
				}
			}
		}

		for c := n.FirstChild; c != nil; c = c.NextSibling {
			traverse(c)
		}
	}

	traverse(doc)
	return links, resources
}

func (d *Downloader) makeAbsoluteURL(href string, baseURL *url.URL) string {
	if href == "" || strings.HasPrefix(href, "#") || strings.HasPrefix(href, "javascript:") {
		return ""
	}

	parsedURL, err := url.Parse(href)
	if err != nil {
		return ""
	}

	absURL := baseURL.ResolveReference(parsedURL)
	return absURL.String()
}

func (d *Downloader) isSameDomain(urlStr string) bool {
	parsedURL, err := url.Parse(urlStr)
	if err != nil {
		return false
	}

	return parsedURL.Host == d.baseURL.Host || parsedURL.Host == ""
}

func (d *Downloader) getLocalPath(u *url.URL) string {
	localPath := filepath.Join(d.outputDir, u.Host, u.Path)

	if strings.HasSuffix(localPath, "/") || localPath == filepath.Join(d.outputDir, u.Host) {
		localPath = filepath.Join(localPath, "index.html")
	}

	if filepath.Ext(localPath) == "" {
		localPath += ".html"
	}

	return localPath
}

func (d *Downloader) saveFile(filePath string, content []byte) error {
	dir := filepath.Dir(filePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	return os.WriteFile(filePath, content, 0644)
}

func main() {
	var (
		maxDepth      int
		outputDir     string
		maxConcurrent int
	)

	flag.IntVar(&maxDepth, "depth", 2, "maximum recursion depth")
	flag.StringVar(&outputDir, "output", "downloaded", "output directory")
	flag.IntVar(&maxConcurrent, "concurrent", 5, "maximum concurrent downloads")
	flag.Parse()

	if flag.NArg() < 1 {
		fmt.Fprintf(os.Stderr, "Usage: wget [OPTIONS] URL\n")
		flag.PrintDefaults()
		os.Exit(1)
	}

	targetURL := flag.Arg(0)

	downloader, err := NewDownloader(targetURL, maxDepth, outputDir, maxConcurrent)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Starting download of %s\n", targetURL)
	fmt.Printf("Max depth: %d, Output: %s, Concurrent: %d\n", maxDepth, outputDir, maxConcurrent)

	start := time.Now()
	if err := downloader.Download(); err != nil {
		fmt.Fprintf(os.Stderr, "Download failed: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("\nDownload completed in %v\n", time.Since(start))
	fmt.Printf("Files saved to: %s\n", outputDir)
}
