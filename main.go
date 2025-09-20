package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net/url"
	"os"
)

type Config struct {
	Inbounds  []Inbound  `json:"inbounds"`
	Log       Log        `json:"log"`
	Outbounds []Outbound `json:"outbounds"`
}

type Inbound struct {
	Listen   string          `json:"listen"`
	Port     int             `json:"port"`
	Protocol string          `json:"protocol"`
	Settings InboundSettings `json:"settings"`
}

type InboundSettings struct {
	UDP bool `json:"udp"`
}

type Log struct {
	LogLevel string `json:"loglevel"`
}

type Outbound struct {
	Protocol       string           `json:"protocol"`
	Settings       OutboundSettings `json:"settings"`
	StreamSettings StreamSettings   `json:"streamSettings"`
}

type OutboundSettings struct {
	Vnext []Vnext `json:"vnext"`
}

type Vnext struct {
	Address string       `json:"address"`
	Port    int          `json:"port"`
	User    []VnextUsers `json:"users"`
}

type VnextUsers struct {
	Encryption string `json:"encryption"`
	Flow       string `json:"flow"`
	ID         string `json:"id"`
}

type StreamSettings struct {
	Network         string          `json:"network"`
	Security        string          `json:"security"`
	RealitySettings RealitySettings `json:"realitySettings"`
}

type RealitySettings struct {
	Fingerprint string `json:"fingerprint"`
	PublicKey   string `json:"publickey"`
	ServerName  string `json:"serverName"`
	ShortID     string `json:"shortId"`
	SpiderX     string `json:"spiderX"`
}

var (
	outputFile string
	customName string
)

func init() {
	flag.StringVar(&customName, "customName", "", "Custom name that will be used in config")
	flag.StringVar(&outputFile, "o", "", "Output file path")

	flag.Parse()
}

func main() {
	args := flag.Args()
	if len(args) != 1 {
		fmt.Println("Usage: json2vless -customName <name> -o <output_file> <source_file>")
		flag.PrintDefaults()
		os.Exit(1)
	}

	sourceFile := args[0]

	if !fileExists(sourceFile) {
		fmt.Printf("Error: Source file %s doesn't exists\n", sourceFile)
		os.Exit(1)
	}

	config, err := readConfig(sourceFile)
	if err != nil {
		panic(err)
	}

	url := generateURL(config, customName)

	err = writeToFile(outputFile, url)
	if err != nil {
		fmt.Printf("Error writing to file: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("%+v\n", url)
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil || !os.IsNotExist(err)
}

func readConfig(sourceFile string) (*Config, error) {
	content, err := os.ReadFile(sourceFile)
	if err != nil {
		panic(err)
	}

	var config Config
	if err := json.Unmarshal(content, &config); err != nil {
		panic(err)
	}

	return &config, nil
}

func generateURL(config *Config, filename string) string {
	vlessURL := fmt.Sprintf(
		"vless://%s@%s:%d?security=%s&sni=%s&fp=%s&pbk=%s&sid=%s&type=%s&flow=%s&encryption=%s#%s",
		config.Outbounds[0].Settings.Vnext[0].User[0].ID,
		config.Outbounds[0].Settings.Vnext[0].Address,
		config.Outbounds[0].Settings.Vnext[0].Port,
		config.Outbounds[0].StreamSettings.Security,
		url.QueryEscape(config.Outbounds[0].StreamSettings.RealitySettings.ServerName),
		config.Outbounds[0].StreamSettings.RealitySettings.Fingerprint,
		url.QueryEscape(config.Outbounds[0].StreamSettings.RealitySettings.PublicKey),
		config.Outbounds[0].StreamSettings.RealitySettings.ShortID,
		config.Outbounds[0].StreamSettings.Network,
		config.Outbounds[0].Settings.Vnext[0].User[0].Flow,
		config.Outbounds[0].Settings.Vnext[0].User[0].Encryption,
		url.QueryEscape(filename),
	)
	return vlessURL
}

func writeToFile(filename, content string) error {
	return os.WriteFile(filename, []byte(content), 0644)
}
