package main

import (
	"encoding/json"
	"html/template"
	"net/http"
	"os"

	"golang.org/x/text/language"
	"golang.org/x/text/message"
)

type Service struct {
	ID          string
	Name        string
	Price       int
	Description string
}

type Category struct {
	Category string
	Services []Service
}

type Package struct {
	ID               string   `json:"id"`
	Name             string   `json:"name"`
	Price            int      `json:"price"`
	Description      string   `json:"description"`
	Features         []string `json:"features"`
	Timeline         string   `json:"timeline"`
	IncludedServices []string `json:"included_services"`
}

var categories []Category
var packages []Package
var serviceMap map[string]Service

func main() {
	// Load services
	data, _ := os.ReadFile("services.json")
	json.Unmarshal(data, &categories)

	// Load packages
	packageData, _ := os.ReadFile("packaged.json")
	json.Unmarshal(packageData, &packages)

	serviceMap = make(map[string]Service)
	for _, category := range categories {
		for _, service := range category.Services {
			serviceMap[service.Name] = service
		}
	}

	http.HandleFunc("/", estimatePage)
	http.HandleFunc("/packages", packagesPage)
	http.HandleFunc("/update", updateTotal)
	http.HandleFunc("/quote", getQuote)
	http.HandleFunc("/package-quote", getPackageQuote)
	http.ListenAndServe(":8080", nil)
}

// estimatePage renders the main estimate page
func estimatePage(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.ParseFiles("templates/index.html"))
	tmpl.Execute(w, categories)
}

// packagesPage renders the packages selection page
func packagesPage(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.New("packages.html").Funcs(*addTemplateFuncs()).ParseFiles("templates/packages.html"))
	tmpl.Execute(w, packages)
}

// getQuote generates a quote based on selected services
func getQuote(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	var selectedServices []Service
	for serviceName := range r.Form {
		if service, exists := serviceMap[serviceName]; exists {
			selectedServices = append(selectedServices, service)
		}
	}

	tmpl := template.Must(template.New("quote.html").Funcs(*addTemplateFuncs()).ParseFiles("templates/quote.html"))
	tmpl.Execute(w, selectedServices)
}

// getPackageQuote generates a quote based on selected package
func getPackageQuote(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	packageID := r.FormValue("package")

	var selectedPackage Package
	for _, pkg := range packages {
		if pkg.ID == packageID {
			selectedPackage = pkg
			break
		}
	}

	tmpl := template.Must(template.New("package-quote.html").Funcs(*addTemplateFuncs()).ParseFiles("templates/package-quote.html"))
	tmpl.Execute(w, selectedPackage)
}

// Utilty functions

func updateTotal(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	total := 0
	for serviceName := range r.Form {
		if service, exists := serviceMap[serviceName]; exists {
			total += service.Price
		}
	}
	formattedTotal := formatCurrency(total)
	w.Write([]byte("R" + formattedTotal))
}

func formatCurrency(amount int) string {
	p := message.NewPrinter(language.English)
	return p.Sprintf("%.2f", float64(amount))
}

func addTemplateFuncs() *template.FuncMap {
	funcMap := template.FuncMap{
		"add": func(a, b int) int {
			return a + b
		},
		"formatCurrency": formatCurrency,
	}
	return &funcMap
}
