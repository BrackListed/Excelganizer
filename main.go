package main

import (
	"bytes"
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

func analyzeFile(fileName string) {
	fileName = strings.TrimSpace(fileName)
	file, err := os.ReadFile(fileName)
	var v any
	if err != nil {
		log.Println("Error reading file: ", err.Error())
	}
	read := bytes.NewReader(file)
	test := xml.NewDecoder(read)
	fmt.Println(test.Decode(&v))
}
