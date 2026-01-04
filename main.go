package main

import (
	"fmt"
	"os"
	"strings"
	"github.com/gocolly/colly/v2"
)


type Book struct {
	Name  string `csv:"Name"`
	Price string `csv:"Price"`
	Stock string `csv:"Stock"`
}

var books []Book

var no int = 0

func main() {

	os.WriteFile("./FantasyBooks.csv", []byte(""), 0644)

	appendToFile("./FantasyBooks.csv", "--->Number=>Name||Price||Stock\n") // adding header row(for csv file)
	fmt.Println("Number, Name, Price, Stock haha")
	
	c := colly.NewCollector()

	c.OnHTML("article.product_pod", ExtractBookDetails)

	var pageNumber int = 0
	for pageNumber <= 50 {
		pageNumber++
		url := fmt.Sprintf("https://books.toscrape.com/catalogue/category/books_1/page-%d.html", pageNumber)
		c.Visit(url)
	}

	fmt.Printf("\n\nTotal number of products: %d\n\n", len(books))

}

func ExtractBookDetails(h *colly.HTMLElement) {
	book := Book{}

	book.Name = h.ChildAttr("h3 a", "title")
	book.Price = strings.TrimSpace(h.DOM.Find("p.price_color").Text())
	book.Stock= strings.TrimSpace(h.DOM.Find("p.instock.availability").Text())

	books = append(books, book)

	no++

	fmt.Printf("--->%d=>%s||%s||%s\n", no, book.Name, book.Price, book.Stock)

	csvRow := fmt.Sprintf("--->%d=>%s||%s||%s\n", no, book.Name, book.Price, book.Stock)
	appendToFile("./FantasyBooks.csv", csvRow)

}

// copy this function to every project for appending to files
func appendToFile(filename string, data string) {
	f, err := os.OpenFile(filename, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0600)
	if err != nil {
		panic(err)
	}

	defer f.Close()

	if _, err = f.WriteString(data); err != nil {
		panic(err)
	}
}