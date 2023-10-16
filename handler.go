package main

import (
	"ascii-art-web/asciifs"
	"html/template"
	"net/http"
)

func HomePageHandler(w http.ResponseWriter, r *http.Request) {

	// Compiler le modèle HTML
	t, err := template.ParseFiles("./htmltemplate/index.html")
	if err != nil {
		http.Error(w, "Erreur lors de la génération de la page", http.StatusInternalServerError)
		return
	}

	// Données pour le modèle
	data := map[string]interface{}{
		"Result": "",
	}

	// Exécuter le modèle HTML en utilisant les données et écrire la réponse HTTP
	if err := t.Execute(w, data); err != nil {
		http.Error(w, "Erreur lors de l'écriture de la réponse", http.StatusInternalServerError)
		return
	}
}

func AsciiArtHandler(w http.ResponseWriter, r *http.Request) {
	// Récupérer les données du texte et de la bannière à partir du formulaire POST
	text := r.FormValue("text")
	banner := r.FormValue("banner")

	// Utiliser la fonction Alaligne pour formater le texte si nécessaire
	//asciifs.Alaligne(text)

	// Utiliser la fonction Read pour lire le fichier de la bannière correspondante
	dict, err := asciifs.Read(banner + ".txt")
	if err != nil {
		// Gérer l'erreur ici (par exemple, renvoyer un message d'erreur à l'utilisateur)
		http.Error(w, "Erreur lors de la lecture de la bannière", http.StatusInternalServerError)
		return
	}

	// Utiliser la fonction PrintArt pour générer l'ASCII art en utilisant le dictionnaire (dict)
	var result string
	asciifs.PrintArt(text, dict, &result)

	// Afficher le résultat sur la page d'accueil en utilisant le modèle HTML
	data := map[string]interface{}{
		"Result": result,
	}
	// Compiler le modèle HTML
	tmpl, err := template.ParseFiles("./htmltemplate/index.html")
	if err != nil {
		http.Error(w, "Erreur lors de la génération de la page", http.StatusInternalServerError)
		return
	}

	// Exécuter le modèle HTML en utilisant les données et écrire la réponse HTTP
	err = tmpl.Execute(w, data)
	if err != nil {
		http.Error(w, "Erreur lors de l'écriture de la réponse", http.StatusInternalServerError)
		return
	}
}
