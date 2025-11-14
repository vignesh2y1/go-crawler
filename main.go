package main

import (
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"net/url"
	"strings"
	"time"
	"github.com/PuerkitoBio/goquery"
	utils "github.com/vignesh2y1/go-crawler/utils"
)

func getRandomUserAgent() string {
	rand.Seed(time.Now().UnixNano())
	return utils.UserAgents[rand.Int()%len(utils.UserAgents)]
}

func checkRelative(href string, baseUrl string) string {
	if strings.HasPrefix(href, "/") {
		return fmt.Sprintf("%s%s", baseUrl, href)
	} else {
		return href
	}
}
func resolveRelativeLinks(href string, baseURL string) (bool, string) {
	resultHref := checkRelative(href, baseURL)
	baseParse, _ := url.Parse(baseURL)
	resultParse, _ := url.Parse(resultHref)

	if baseParse != nil && resultParse != nil {
		if baseParse.Host == resultParse.Host {
			return true, resultHref
		}
	}
	return false, ""
}

func discoverLinks(response *http.Response, baseURL string) []string {
	if response == nil {
		return []string{}
	}
	foundUrls := []string{}
	doc, err := goquery.NewDocumentFromReader(response.Body)
	if err != nil {
		log.Println("error while goquery while link discover ", err)
		return []string{}
	}

	doc.Find("a").Each(func(i int, s *goquery.Selection) {
		res, _ := s.Attr("href")
		foundUrls = append(foundUrls, res)
	})

	return foundUrls

}

func getRequest(targerUrl string) (*http.Response, error) {
	client := &http.Client{}

	req, err := http.NewRequest("GET", targerUrl, nil)
	if err != nil {
		log.Fatal("error while get the Url see the getRequest block in code(point -1) ", err)
		return nil, err
	}
	req.Header.Set("User-Agent", getRandomUserAgent())

	res, err := client.Do(req)
	if err != nil {
		log.Fatal("error while get the Url see the getRequest block in code(point -1) ", err)
		return nil, err
	}

	return res, nil
}

var tokens = make(chan struct{}, 5)

func Crawl(targerUrl string, baseUrl string) []string {
	log.Println("  Crawl point -> " + targerUrl)
	tokens <- struct{}{}
	resp, _ := getRequest(targerUrl)
	<-tokens
	var foundURLs []string
	links := discoverLinks(resp, baseUrl)

	for _, link := range links {
		ok, correctLink := resolveRelativeLinks(link, baseUrl)
		if ok {
			if correctLink != "" {
				foundURLs = append(foundURLs, correctLink)
			}
		}
	}
	ParseHTML(resp)

	return foundURLs

}

func ParseHTML(response *http.Response) {

}

func main() {
	fmt.Println("crawler started")
	var n int
	n++
	workList := make(chan []string)

	baseUrl := "https://www.amazon.in/"

	go func() {
		workList <- []string{baseUrl}
	}()

	seen := make(map[string]bool)
	seen[baseUrl] = false
	for ; n > 0; n-- {
		list := <-workList
		for _, link := range list {
			if !seen[link] {
				seen[link] = true
				n++
				go func(link string, baseUrl string) {
					foundLinks := Crawl(link, baseUrl)

					if foundLinks != nil {
						workList <- foundLinks
					}
				}(link, baseUrl)
			}

		}

	}

	fmt.Println("end")

}
