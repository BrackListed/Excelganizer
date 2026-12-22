package main

import (
	xml "encoding/xml"
	"fmt"
	"log"
	"os"
	"os/exec"
	"strings"
)

func main() {
	fileName := prompt()
	analyzeFile(fileName)
}

func prompt() string {
	fmt.Println("Select a file...")
	fileName, err := exec.Command("powershell", "-NoProfile", "-STA", "-Command", `Add-Type -AssemblyName System.Windows.Forms; $f = New-Object System.Windows.Forms.OpenFileDialog; $f.ShowHelp = $true; if ($f.ShowDialog() -eq 'OK') { $f.FileName }`).Output() //Powershell command to open the file selector and returns a filename that includes directory
	if err != nil {
		log.Println("Error opening the file selector & retrieving the filename: ", err.Error())
	}
	return string(fileName)
}

type Cell struct {
	Value string `xml:"v"` //says <v>
}

type Row struct {
	Row []Cell `xml:"c"` //says <c>
}

type Worksheet struct {
	SheetData []Row `xml:"sheetData"` //basically says <sheetData>
}

func analyzeFile(fileName string) {
	var v Worksheet
	fileName = strings.TrimSpace(fileName)
	file, err := os.ReadFile(fileName)
	if err != nil {
		log.Println("Error reading file: ", err.Error())
	}
	xml.Unmarshal(file, &v)
	fmt.Println(v)
}
