package main

import (
	"html/template"
	"net/http"
)

// This function is for when a user enters the web page for the first time
func homeHandler(w http.ResponseWriter, r *http.Request) {
	// check if the path is not exactly the root path, if not return 404
	if r.URL.Path != "/" {
		http.Error(w, "Page Not Found", http.StatusNotFound)
		return
	}
	//look inside the templates folder and load into memory
	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	// execute and send the empty page to the browser
	tmpl.Execute(w, nil)
}

func asciiHandler(w http.ResponseWriter, r *http.Request) {
	// If a request knocks on this door using anything other than POST, reject it
	if r.Method != "POST" {
		http.Error(w, "Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	// extract the input using the name attributes
	userInput := r.FormValue("text")
	userBanner := r.FormValue("banner")

	// Generate the ascii art
	asciiResult, err := printAscii(userInput, userBanner)
	if err != nil {
		http.Error(w, "Internal Server Error: Generation Failed", http.StatusInternalServerError)
		return
	}

	// load the template
	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	// execute and send the asciiResult to the webpage
	w.WriteHeader(http.StatusOK)
	err = tmpl.Execute(w, asciiResult)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
}

func main() {

	// Initial Load: when the user first visit the page
	http.HandleFunc("/", homeHandler)

	// Form Submission: when the user clicks on generate
	http.HandleFunc("/ascii-art", asciiHandler)

	// Gatekeeper or Server Engine(starts the 24/7 network listening loop on the port)
	http.ListenAndServe(":8080", nil)
}
