package userapp

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

type config struct {
	ServerAddress string `json:"server_address"`
	MySQLURL      string `json:"mysql_connection_string"`
}

func loadConfig() (*config, error) {
	if len(os.Args) < 2 {
		return nil, errors.New("missing config file path argument")
	}

	path := os.Args[1]

	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open config file: %w", err)
	}
	defer f.Close()

	var result config

	err = json.NewDecoder(f).Decode(&result)
	if err != nil {
		return nil, fmt.Errorf("decode json: %w", err)
	}

	return &result, nil
}
