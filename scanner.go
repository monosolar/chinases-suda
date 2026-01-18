package main

import (
	"compress/gzip"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"golang.org/x/net/html"
)

type SitemapIndex struct {
	XMLName  xml.Name  `xml:"sitemapindex"`
	Sitemaps []Sitemap `xml:"sitemap"`
}

type URLSet struct {
	XMLName xml.Name  `xml:"urlset"`
	URLs    []Sitemap `xml:"url"`
}

type Sitemap struct {
	Loc     string `xml:"loc"`
	LastMod string `xml:"lastmod"`
}

func timer() func() time.Duration {
	start := time.Now()
	return func() time.Duration {
		return time.Since(start)
	}
}

func Scanner(id string) {
	var switcher func(url string)
	var getH1Tags func(respBody io.ReadCloser, url string)
	var getSitemaps func(respBody any)
	var getUnzipped func(respBody io.ReadCloser)
	iterations := 0
	var wg sync.WaitGroup

	getH1Tags = func(respBody io.ReadCloser, url string) {
		defer respBody.Close()

		exTimer := timer()
		doc, err := html.Parse(respBody)
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		var processAllProduct func(*html.Node)
		processAllProduct = func(n *html.Node) {
			if n.Type == html.ElementNode && n.Data == "h1" {
				resultValue := n.FirstChild.Data
				LogEvent([]string{id, "parse", url, resultValue, exTimer().String()})
				return
			}
			// traverse the child nodes
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				processAllProduct(c)
			}
		}
		// make a recursive call to your function
		processAllProduct(doc)

	}

	getSitemaps = func(respBody any) {
		if rc, ok := respBody.(io.ReadCloser); ok {
			defer rc.Close()
		}

		rc, ok := respBody.(io.Reader)

		if !ok {
			return
		}

		body, err := io.ReadAll(rc)
		if err != nil {
			fmt.Println("Error reading body:", err)
			return
		}

		var root struct {
			XMLName xml.Name
		}
		if err := xml.Unmarshal(body, &root); err != nil {
			fmt.Println("Error determining root tag:", err)
			return
		}

		switch root.XMLName.Local {
		case "sitemapindex":
			var sitemapIndex SitemapIndex
			if err := xml.Unmarshal(body, &sitemapIndex); err != nil {
				fmt.Println("Error parsing XML:", err)
				return
			}

			for _, sitemap := range sitemapIndex.Sitemaps {
				wg.Add(1)
				go func() {
					defer wg.Done()
					switcher(sitemap.Loc)
				}()

			}
		case "urlset":
			var urlset URLSet
			if err := xml.Unmarshal(body, &urlset); err != nil {
				fmt.Println("Error parsing urlset:", err)
				return
			}
			for _, u := range urlset.URLs {
				wg.Add(1)
				go func() {
					defer wg.Done()
					switcher(u.Loc)
				}()

			}
		default:
			fmt.Println("Unknown XML root element:", root.XMLName.Local)
		}

	}

	getUnzipped = func(respBody io.ReadCloser) {
		defer respBody.Close()

		exTimer := timer()
		gzReader, err := gzip.NewReader(respBody)
		if err != nil {
			panic(err)
		}
		defer gzReader.Close()
		LogEvent([]string{id, "unzipped", exTimer().String()})
		getSitemaps(gzReader)
	}

	switcher = func(url string) {
		iterations++

		exTimer := timer()
		respBody, status := fetchURL(url)
		LogEvent([]string{id, "fetched", url, status, exTimer().String()})

		if strings.HasSuffix(url, ".gz") {
			getUnzipped(respBody)
			return
		}

		if strings.Contains(status, "application/xml") {
			getSitemaps(respBody)
			return
		}

		if strings.Contains(status, "text/html") {
			getH1Tags(respBody, url)
			return
		}
	}

	start := time.Now()
	LogEvent([]string{id, "start", start.String()})
	//switcher("https://www.nerdwallet.com/blog/wp-sitemap.xml")
	switcher("https://www.nerdwallet.com/blog/wp-sitemap-posts-articles-1.xml")
	//switcher("https://catalog.onliner.by/sitemap.xml")
	wg.Wait()
	LogEvent([]string{id, "end", time.Now().String(), time.Since(start).String()})
}

func fetchURL(url string) (io.ReadCloser, string) {
	req, err := http.NewRequest("GET", url, nil)

	if err != nil {
		panic(err)
	}

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		panic(err)
	}

	return resp.Body, resp.Header.Get("Content-Type")
}
