//go:build ignore

// Render the same project template when the macOS sandbox prevents the
// Wails CLI from checking the OS version. Run from the project root.
package main

import (
	"encoding/json"
	"html/template"
	"log"
	"os"
	"strings"
)

func main() {
	var project struct {
		Name, OutputFilename string
		Info                 struct {
			ProductName, ProductVersion, Comments string
			FileAssociations, Protocols           []any
		}
	}
	cfg, err := os.ReadFile("wails.json")
	if err != nil {
		log.Fatal(err)
	}
	if err = json.Unmarshal(cfg, &project); err != nil {
		log.Fatal(err)
	}
	if project.Name != "PocketElfStarter" || project.OutputFilename != project.Name || project.Info.ProductVersion == "" || len(project.Info.FileAssociations)+len(project.Info.Protocols) != 0 {
		log.Fatal("請使用 Wails CLI 封裝已自訂的應用程式")
	}
	plist, err := template.New("Info.plist").Funcs(template.FuncMap{"safeBundleID": strings.ToLower}).ParseFiles("build/darwin/Info.plist")
	if err != nil {
		log.Fatal(err)
	}
	if err = plist.Execute(os.Stdout, project); err != nil {
		log.Fatal(err)
	}
}
