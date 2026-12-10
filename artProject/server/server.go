package server

import (
	"artProject/decoder"
	"fmt"
	"html/template"
	"net/http"
)

// Start: "Get ready, guys! Something is coming!"
func Start() {

	// Handle: "First things first! We have static files to serve.
	// Let's figure out how to deal with them!"
	// StripPrefix: "Don't look at me, I just remove /static/ from the URL. FileServer knows what to do"
	// FileServer: "I'll find the file and send it back. Where is it?"
	// Dir: "It's right there in the static folder, you mor**!"
	// The URL path and the local folder may have different names
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	// HandleFunc: "Alright, homepage team! What if someone wants to open our website?"
	// func: "Don't worry! I'll take care of it!"
	// w: "Great! I can talk to the browser!"
	// r: "I'll read what the browser is asking for..."
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {

		// func: "r, anything different from the homepage,
		// you turn it back or you turn it to ash!"
		if r.URL.Path != "/" {

			// w: "You heard the Captain! Here's your 404!"
			http.NotFound(w, r)
			return
		}

		// func: "r.. We're here to show just the homepage, not to process his data!
		// GET only. Anything else, reject it!"
		if r.Method != http.MethodGet {

			// w: "Sorry, mate! Wrong method, wrong department!
			// Here's your 405!"
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		// r: "Alright, everything checks out! The human just wants to see our homepage!"
		// func: "So cute! But where's our webpage?"
		// ParseFiles: "Leave that to me! Give me the HTML file,
		// I'll read it, parse it and prepare the template for you!"
		page, err := template.ParseFiles("templates/index.html")

		// func: "And what if something goes wrong?"
		if err != nil {

			// w: "Seriously? We haven't even opened the bloody homepage yet!
			// Sorry, mate! Here's your 500!"
			http.Error(w, "Could not load page", http.StatusInternalServerError)
			return
		}

		// func: "Alright, the template is ready! Let's show our homepage!"
		// w: "Wait! Let me tell the human that we're speaking HTML first!"
		w.Header().Set("Content-Type", "text/html; charset=utf-8")

		// func: "Nope! Nobody has asked us to decode anything yet.
		// Just give back the homepage!"
		err = page.Execute(w, nil)

		// Execute: "Done! Unless something went wrong, of course..."
		// func: "If you messed something up, report it to the server!"
		if err != nil {
			fmt.Println(err)
		}
	})

	// HandleFunc: "Alright, decoder team! Are we ready in case the human actually wants to decode something?"
	// func: "I've got a plan for that!"
	// w: "Here I am again!"
	// r: "Oh God... you again?"
	http.HandleFunc("/decoder", func(w http.ResponseWriter, r *http.Request) {

		// r: "OK, so if I get a POST, I'll take whatever is written in the encoded field."
		if r.Method != http.MethodPost {

			// w: "Umm...  I can say "sorry, but your method is not allowed.
			// Here's your error message and status code!"
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		// r: "Ok, so if he send a POST I take what he writes in the encoded field"
		encoded := r.FormValue("encoded")

		// func: "Yes, and then you give me that string, and I'll send it to our Decoder"
		// Decoder: "I can just run the code and give back the decoded art and a code..."
		art, code := decoder.Decoder(encoded)

		// func: "Good, so we can know if everythng went well!"
		if code != 0 {

			// w: "Yes, and if not I can tell "Sorry mate, your input is invalid. Here's a 400!""
			http.Error(w, "Error", http.StatusBadRequest)
			return
		}

		// func: "Ok, so when we get the art ready we need to prepare the webpage! But how?"
		// ParseFiles: "Just give me the HTML template! I know how to prepare it!
		// I can read it, parse it and I can tell if something is wrong"
		page, err := template.ParseFiles("templates/index.html")
		if err != nil {

			// w: "And if not... I can tell "Umm... sorry, but we've had a little internal problem!"
			// because PROBABLY someone made a mess in the html code... or something else..."
			http.Error(w, "Could not load page", http.StatusInternalServerError)
			return
		}

		// func: "Fine.. fine..  if everything is ready, we can finally answer him"
		// w: "Yes and hold my tea, r! First of all, I need to tell the browser that we're speaking HTML!"
		w.Header().Set("Content-Type", "text/html; charset=utf-8")

		// w: "And.. good news, mate! I will tell that everything went well... Here's your 202 Accepted!"
		// And hold it tight cause I don't go back from now on!"
		w.WriteHeader(http.StatusAccepted)

		// Execute: "Sure thing, w! While you're busy talking,
		// I have to do all the work for you!
		// I'll put the art into the page template and write the result,
		// if you allow me...
		err = page.Execute(w, art)

		// w: "I do! But if YOU mess something up, report the error to the server console, not to the browser!
		// I've already sold him my 202 Accepted!"
		if err != nil {
			fmt.Println(err)
		}
	})

	// Start: "Alright, everybody knows what to do. Are we ready?"
	// fmt: "Let me tell the human where the grand opening is!"
	fmt.Println("Starting server on http://localhost:8080")

	// Start: "Damn! OK... open the doors!"
	// ListenAndServe: "Sure! I'll listen for incoming requests on port 8080.
	// But... where should I send them?"
	// Start: "C'mon! Just use DefaultServeMux! We've already registered everyone!"
	// ListenAndServe: "Perfect! We're open for business!"
	err := http.ListenAndServe(":8080", nil)

	// ListenAndServe: "Boss... we've got a problem! Someone else is using our port!"
	// Start: "For God's sake! We haven't even opened yet! Report the error!"
	if err != nil {
		fmt.Println(err)
	}

}
