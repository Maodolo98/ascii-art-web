package main

import (
	"fmt"
	"html/template"
	"net/http"
	"os"
	"strings"
)

// Fonction pour lire les fichiers de bannière et les stocker dans une map
func Read(file string) (map[rune][]string, error) {
	input, err := os.ReadFile(file)
	if err != nil {
		return nil, fmt.Errorf("erreur de lecture %v", err)
	}
	tab := map[rune][]string{}

	rep := strings.ReplaceAll(string(input), "\r", "")
	div := strings.Split(rep, "\n")

	key := ' '
	lignes := []string{}
	i := 1
	for j, ligne := range div {
		if j == 0 {
			continue
		}
		if i%9 == 0 {
			lignes = append(lignes, ligne)
			tab[key] = lignes
			key++
			lignes = nil
		}
		if ligne != "" {
			lignes = append(lignes, ligne)
		}
		i++
	}

	return tab, nil
}

// Fonction pour formater le texte avec des sauts de ligne "\n"
func Alaligne(text string) {
	if len(text) == 0 {
		os.Exit(0)
	}

	var RuneText = []rune(text)

	var actif = false
	for i := 0; i < len(RuneText); i = i + 2 {
		if RuneText[i] == '\\' && RuneText[i+1] == 'n' {
			actif = true
		} else {
			actif = false
			break
		}
		if i+1 == len(RuneText) {
			actif = true
			break
		}
	}
	if actif {
		for i := 0; i < len(RuneText); i++ {
			if i+1 == len(RuneText) {
				os.Exit(0)
			}
			if RuneText[i] == '\\' && RuneText[i+1] == 'n' {
				fmt.Println()
			}
		}
	}
}

// Fonction pour générer l'ASCII art en utilisant les fichiers de bannière et le texte
func PrintArt(s string, tab map[rune][]string, result *string) {
	lines := strings.Split(strings.ReplaceAll(s, "\\n", "\n"), "\n")

	for _, line := range lines {

		if line == "" {
			*result += "\n"
			continue
		}
		ma := []rune(s)
		if len(ma) != len(s) {
			*result += "les caracteres speciaux ne sont prises en compte"
			return
		}
		// Parcourir chaque ligne de la map avec une taille maximale de 8
		for i := 0; i < 8; i++ {
			// Parcourir chaque ligne du caractère
			for x := 0; x < len(line); x++ {
				*result += tab[rune(line[x])][i]
			}
			*result += "\n"

		}
	}
}
var homePageHTML = `
<html>
<head>
	<title>ASCII Art Generator</title>
</head>
<body>
	<h1>ASCII Art Generator</h1>
	<form action="/ascii-art" method="POST">
		<textarea name="text" rows="5" cols="40" placeholder="Entrez votre texte ici"></textarea>
		<br>
		<input type="radio" name="banner" value="standard"> Standard
		<input type="radio" name="banner" value="shadow"> Shadow
		<input type="radio" name="banner" value="thinkertoy"> ThinkerToy
		<br>
		<input type="submit" value="Générer ASCII Art">
	</form>
	{{if .Result}}
	<h2>Résultat:</h2>
	<pre>{{.Result}}</pre>
	{{end}}
</body>
</html>
`

func HomePageHandler(w http.ResponseWriter, r *http.Request) {


	// Compiler le modèle HTML
	t, err := template.New("home").Parse(homePageHTML)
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
	Alaligne(text)

	// Utiliser la fonction Read pour lire le fichier de la bannière correspondante
	dict, err := Read(banner + ".txt")
	if err != nil {
		// Gérer l'erreur ici (par exemple, renvoyer un message d'erreur à l'utilisateur)
		http.Error(w, "Erreur lors de la lecture de la bannière", http.StatusInternalServerError)
		return
	}

	// Utiliser la fonction PrintArt pour générer l'ASCII art en utilisant le dictionnaire (dict)
	var result string
	PrintArt(text, dict, &result)

	// Afficher le résultat sur la page d'accueil en utilisant le modèle HTML
	data := map[string]interface{}{
		"Result": result,
	}
	// Compiler le modèle HTML
	tmpl, err := template.New("home").Parse(homePageHTML)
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

func main() {
	http.HandleFunc("/", HomePageHandler)
	http.HandleFunc("/ascii-art", AsciiArtHandler)

	// Démarrer le serveur HTTP sur le port 8080
	fmt.Println("Serveur en cours d'exécution sur le port 8080...")
	fmt.Println("http://localhost:8080")

	http.ListenAndServe(":8080", nil)
}
