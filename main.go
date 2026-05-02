package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/xuri/excelize/v2"
)

type ResponseData struct {
	Text     string `json:"text"`
	URL      string `json:"url"`
	Type     string `json:"type"`
	Tag      string `json:"tag"`
	MetaData string `json:"metadata"`
	Date     string `json:"date"`
}

func scrapeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not supported", http.StatusMethodNotAllowed)
		return
	}

	url := r.URL.Query().Get("url")
	if url == "" {
		http.Error(w, "URL parameter is missing", http.StatusBadRequest)
		return
	}

	if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
		url = "https://" + url
	}

	response, err := http.Get(url)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error during HTTP request: %v", err), http.StatusInternalServerError)
		return
	}
	defer func() {
		if cerr := response.Body.Close(); cerr != nil {
			log.Printf("Error closing response body: %v", cerr)
		}
	}()

	if response.StatusCode != http.StatusOK {
		http.Error(w, fmt.Sprintf("Failed to access the page, status code %d", response.StatusCode), http.StatusInternalServerError)
		return
	}

	doc, err := goquery.NewDocumentFromReader(response.Body)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error reading HTML document: %v", err), http.StatusInternalServerError)
		return
	}

	var data []ResponseData

	metaData := make(map[string]string)
	doc.Find("meta").Each(func(i int, s *goquery.Selection) {
		name, _ := s.Attr("name")
		property, _ := s.Attr("property")
		content, _ := s.Attr("content")
		key := name
		if key == "" {
			key = property
		}
		if key != "" && content != "" {
			metaData[key] = content
		}
	})

	if title := doc.Find("title").Text(); title != "" {
		data = append(data, ResponseData{
			Text:     title,
			URL:      "",
			Type:     "title",
			Tag:      "title",
			MetaData: "",
			Date:     time.Now().Format("2006-01-02"),
		})
	}

	doc.Find("h1, h2, h3, h4, h5, h6").Each(func(i int, s *goquery.Selection) {
		if text := strings.TrimSpace(s.Text()); text != "" {
			data = append(data, ResponseData{
				Text:     text,
				URL:      "",
				Type:     "heading",
				Tag:      s.Get(0).Data,
				MetaData: "",
				Date:     time.Now().Format("2006-01-02"),
			})
		}
	})

	doc.Find("p").Each(func(i int, s *goquery.Selection) {
		if text := strings.TrimSpace(s.Text()); text != "" {
			data = append(data, ResponseData{
				Text:     text,
				URL:      "",
				Type:     "paragraph",
				Tag:      "p",
				MetaData: "",
				Date:     time.Now().Format("2006-01-02"),
			})
		}
	})

	doc.Find("ul, ol").Each(func(i int, s *goquery.Selection) {
		listType := s.Get(0).Data
		s.Find("li").Each(func(j int, li *goquery.Selection) {
			if text := strings.TrimSpace(li.Text()); text != "" {
				data = append(data, ResponseData{
					Text:     text,
					URL:      "",
					Type:     "list-item",
					Tag:      listType + "-li",
					MetaData: "",
					Date:     time.Now().Format("2006-01-02"),
				})
			}
		})
	})

	doc.Find("a").Each(func(i int, s *goquery.Selection) {
		href, exists := s.Attr("href")
		if text := strings.TrimSpace(s.Text()); exists && href != "" && text != "" {
			if strings.HasPrefix(href, "/") {
				href = getBaseURL(url) + href
			}
			data = append(data, ResponseData{
				Text:     text,
				URL:      href,
				Type:     "link",
				Tag:      "a",
				MetaData: "",
				Date:     time.Now().Format("2006-01-02"),
			})
		}
	})

	doc.Find("img").Each(func(i int, s *goquery.Selection) {
		src, exists := s.Attr("src")
		alt, _ := s.Attr("alt")
		if exists && src != "" {
			if strings.HasPrefix(src, "/") {
				src = getBaseURL(url) + src
			}
			data = append(data, ResponseData{
				Text:     alt,
				URL:      src,
				Type:     "image",
				Tag:      "img",
				MetaData: "",
				Date:     time.Now().Format("2006-01-02"),
			})
		}
	})

	doc.Find("table").Each(func(tableIdx int, table *goquery.Selection) {
		var tableData strings.Builder
		table.Find("tr").Each(func(rowIdx int, row *goquery.Selection) {
			if rowIdx > 0 {
				tableData.WriteString("\n")
			}
			row.Find("th, td").Each(func(colIdx int, cell *goquery.Selection) {
				if colIdx > 0 {
					tableData.WriteString(" | ")
				}
				tableData.WriteString(strings.TrimSpace(cell.Text()))
			})
		})
		if tableData.Len() > 0 {
			data = append(data, ResponseData{
				Text:     tableData.String(),
				URL:      "",
				Type:     "table",
				Tag:      "table",
				MetaData: "",
				Date:     time.Now().Format("2006-01-02"),
			})
		}
	})

	for key, value := range metaData {
		data = append(data, ResponseData{
			Text:     value,
			URL:      "",
			Type:     "metadata",
			Tag:      key,
			MetaData: "",
			Date:     time.Now().Format("2006-01-02"),
		})
	}

	if strings.Contains(r.Header.Get("Accept"), "application/json") {
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(data); err != nil {
			http.Error(w, fmt.Sprintf("Error encoding JSON: %v", err), http.StatusInternalServerError)
		}
		return
	}

	f := excelize.NewFile()
	defer func() {
		if err := f.Close(); err != nil {
			log.Printf("Error closing Excel file: %v", err)
		}
	}()

	index, err := f.NewSheet("Данные")
	if err != nil {
		http.Error(w, fmt.Sprintf("Error creating sheet: %v", err), http.StatusInternalServerError)
		return
	}
	if err := f.DeleteSheet("Sheet1"); err != nil {
		log.Printf("Error deleting sheet: %v", err)
	}
	f.SetActiveSheet(index)

	const (
		darkBg          = "0A001A"
		headerColor     = "5A189A"
		textColor       = "E0AAFF"
		headerTextColor = "FFFFFF"
		purpleColor     = "5A189A"
	)

	styles := map[string]*excelize.Style{
		"title": {
			Font:      &excelize.Font{Bold: true, Size: 16, Color: headerTextColor, Family: "Arial"},
			Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
			Fill:      excelize.Fill{Type: "pattern", Color: []string{headerColor}, Pattern: 1},
		},
		"emptyRow": {
			Fill: excelize.Fill{Type: "pattern", Color: []string{darkBg}, Pattern: 1},
		},
		"info": {
			Font:      &excelize.Font{Size: 12, Color: textColor, Family: "Arial"},
			Alignment: &excelize.Alignment{Horizontal: "center"},
			Fill:      excelize.Fill{Type: "pattern", Color: []string{darkBg}, Pattern: 1},
		},
		"header": {
			Font:      &excelize.Font{Bold: true, Size: 12, Color: headerTextColor, Family: "Arial"},
			Fill:      excelize.Fill{Type: "pattern", Color: []string{headerColor}, Pattern: 1},
			Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
		},
		"cell": {
			Font:      &excelize.Font{Color: textColor, Family: "Arial"},
			Fill:      excelize.Fill{Type: "pattern", Color: []string{darkBg}, Pattern: 1},
			Alignment: &excelize.Alignment{WrapText: true, Vertical: "top"},
		},
		"url": {
			Font:      &excelize.Font{Color: "C77DFF", Underline: "single", Family: "Arial"},
			Fill:      excelize.Fill{Type: "pattern", Color: []string{darkBg}, Pattern: 1},
			Alignment: &excelize.Alignment{WrapText: true, Vertical: "top"},
		},
		"purple": {
			Fill: excelize.Fill{Type: "pattern", Color: []string{purpleColor}, Pattern: 1},
		},
	}

	styleIDs := make(map[string]int)
	for name, style := range styles {
		id, err := f.NewStyle(style)
		if err != nil {
			http.Error(w, fmt.Sprintf("Error creating style: %v", err), http.StatusInternalServerError)
			return
		}
		styleIDs[name] = id
	}

	setCell := func(cell, value string, style string) {
		f.SetCellValue("Данные", cell, value)
		if style != "" {
			f.SetCellStyle("Данные", cell, cell, styleIDs[style])
		}
	}

	mergeAndStyle := func(start, end string, style string) {
		f.MergeCell("Данные", start, end)
		f.SetCellStyle("Данные", start, end, styleIDs[style])
	}

	setCell("B1", "ParseCore — профессиональный парсинг данных", "title")
	mergeAndStyle("B1", "G1", "title")
	f.SetCellStyle("Данные", "A1", "A1", styleIDs["purple"])
	f.SetCellStyle("Данные", "H1", "H1", styleIDs["purple"])

	setCell("B2", "Результаты анализа сайта", "title")
	mergeAndStyle("B2", "G2", "title")
	f.SetCellStyle("Данные", "A2", "A2", styleIDs["purple"])
	f.SetCellStyle("Данные", "H2", "H2", styleIDs["purple"])

	f.SetRowHeight("Данные", 3, 20)
	f.SetCellStyle("Данные", "A3", "H3", styleIDs["emptyRow"])
	f.SetCellStyle("Данные", "A3", "A3", styleIDs["purple"])
	f.SetCellStyle("Данные", "H3", "H3", styleIDs["purple"])

	setCell("B4", "URL сайта: "+url, "info")
	mergeAndStyle("B4", "G4", "info")
	f.SetCellStyle("Данные", "A4", "A4", styleIDs["purple"])
	f.SetCellStyle("Данные", "H4", "H4", styleIDs["purple"])

	setCell("B5", "Дата и время анализа: "+time.Now().Format("2006-01-02 15:04"), "info")
	mergeAndStyle("B5", "G5", "info")
	f.SetCellStyle("Данные", "A5", "A5", styleIDs["purple"])
	f.SetCellStyle("Данные", "H5", "H5", styleIDs["purple"])

	f.SetRowHeight("Данные", 6, 20)
	f.SetCellStyle("Данные", "A6", "H6", styleIDs["emptyRow"])
	f.SetCellStyle("Данные", "A6", "A6", styleIDs["purple"])
	f.SetCellStyle("Данные", "H6", "H6", styleIDs["purple"])

	headers := []string{"Тип", "Тег", "Содержимое", "Ссылка", "Метаданные", "Дата"}
	for i, header := range headers {
		cell := fmt.Sprintf("%c7", 'B'+i)
		setCell(cell, header, "header")
	}
	f.SetCellStyle("Данные", "A7", "A7", styleIDs["purple"])
	f.SetCellStyle("Данные", "H7", "H7", styleIDs["purple"])

	for i, item := range data {
		rowIdx := i + 8
		setCell(fmt.Sprintf("B%d", rowIdx), item.Type, "")
		setCell(fmt.Sprintf("C%d", rowIdx), item.Tag, "")
		setCell(fmt.Sprintf("D%d", rowIdx), item.Text, "")
		setCell(fmt.Sprintf("E%d", rowIdx), item.URL, "")
		setCell(fmt.Sprintf("F%d", rowIdx), item.MetaData, "")
		setCell(fmt.Sprintf("G%d", rowIdx), item.Date, "")

		if item.URL != "" {
			f.SetCellStyle("Данные", fmt.Sprintf("E%d", rowIdx), fmt.Sprintf("E%d", rowIdx), styleIDs["url"])
			if err := f.SetCellHyperLink("Данные", fmt.Sprintf("E%d", rowIdx), item.URL, "External"); err != nil {
				log.Printf("Error setting hyperlink: %v", err)
			}
		}
		f.SetCellStyle("Данные", fmt.Sprintf("B%d", rowIdx), fmt.Sprintf("G%d", rowIdx), styleIDs["cell"])
		f.SetCellStyle("Данные", fmt.Sprintf("A%d", rowIdx), fmt.Sprintf("A%d", rowIdx), styleIDs["purple"])
		f.SetCellStyle("Данные", fmt.Sprintf("H%d", rowIdx), fmt.Sprintf("H%d", rowIdx), styleIDs["purple"])
	}

	lastRow := len(data) + 8
	f.SetRowHeight("Данные", lastRow, 20)
	f.SetCellStyle("Данные", fmt.Sprintf("A%d", lastRow), fmt.Sprintf("H%d", lastRow), styleIDs["purple"])

	f.SetColWidth("Данные", "B", "B", 20)
	f.SetColWidth("Данные", "C", "C", 20)
	f.SetColWidth("Данные", "D", "D", 70)
	f.SetColWidth("Данные", "E", "E", 40)
	f.SetColWidth("Данные", "F", "F", 30)
	f.SetColWidth("Данные", "G", "G", 15)

	f.SetRowHeight("Данные", 1, 25)
	f.SetRowHeight("Данные", 2, 25)
	f.SetRowHeight("Данные", 7, 25)

	if err := f.AutoFilter("Данные", "B7:G7", []excelize.AutoFilterOptions{}); err != nil {
		log.Printf("Error setting auto filter: %v", err)
	}

	fileName := "ParseCore_" + getCleanDomainName(url) + ".xlsx"
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%s", fileName))
	if err := f.Write(w); err != nil {
		http.Error(w, fmt.Sprintf("Error writing Excel file: %v", err), http.StatusInternalServerError)
	}
}

func getBaseURL(url string) string {
	parts := strings.Split(url, "/")
	if len(parts) >= 3 {
		return strings.Join(parts[:3], "/")
	}
	return url
}

func getCleanDomainName(url string) string {
	url = strings.TrimPrefix(url, "http://")
	url = strings.TrimPrefix(url, "https://")
	url = strings.TrimPrefix(url, "www.")
	parts := strings.Split(url, "/")
	domain := parts[0]
	return strings.ReplaceAll(domain, ".", "_")
}

func main() {
	http.HandleFunc("/scrape", scrapeHandler)
	fs := http.FileServer(http.Dir("./static"))
	http.Handle("/", fs)
	port := ":8080"
	log.Printf("Server started at http://localhost%s", port)
	log.Fatal(http.ListenAndServe("0.0.0.0"+port, nil))
}
