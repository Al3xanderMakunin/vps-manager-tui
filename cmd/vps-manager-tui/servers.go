package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/viper"
	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
)

type server struct {
	Name string `json:"name" mapstructure:"name"`
	Host string `json:"host" mapstructure:"host"`
	Port string `json:"port" mapstructure:"port"`
	User string `json:"user" mapstructure:"user"`
	Key  string `json:"key_file" mapstructure:"key_file"`
}

func validPort(value string) error {
	port, err := strconv.Atoi(value)
	if err != nil || port < 1 || port > 65535 {
		return errors.New("Введите порт от 1 до 65535")
	}
	return nil
}

func loadServers(path string) ([]server, error) {
	config := viper.New()
	config.SetConfigFile(path)
	config.SetConfigType("json")
	if err := config.ReadInConfig(); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	var servers []server
	if err := config.UnmarshalKey("servers", &servers); err != nil {
		return nil, err
	}
	for i, s := range servers {
		if err := validPort(s.Port); err != nil || s.Name == "" || s.Host == "" || s.User == "" || s.Key == "" {
			return nil, fmt.Errorf("неполная или некорректная запись сервера №%d", i+1)
		}
	}
	return servers, nil
}

func saveServers(path string, servers []server) error {
	data, err := json.MarshalIndent(map[string][]server{"servers": servers}, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, ".servers-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, writeErr := file.Write(append(data, '\n'))
	if err := errors.Join(writeErr, file.Close()); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}

func uptime(s server) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	keyPath := s.Key
	if relative, ok := strings.CutPrefix(keyPath, "~/"); ok {
		keyPath = filepath.Join(home, relative)
	}
	key, err := os.ReadFile(keyPath)
	if err != nil {
		return "", err
	}
	signer, err := ssh.ParsePrivateKey(key)
	if err != nil {
		return "", fmt.Errorf("чтение ключа SSH: %w", err)
	}
	checkHost, err := knownhosts.New(filepath.Join(home, ".ssh", "known_hosts"))
	if err != nil {
		return "", fmt.Errorf("чтение known_hosts: %w", err)
	}

	address := net.JoinHostPort(strings.Trim(s.Host, "[]"), s.Port)
	deadline := time.Now().Add(10 * time.Second)
	conn, err := net.DialTimeout("tcp", address, time.Until(deadline))
	if err != nil {
		return "", err
	}
	defer conn.Close()
	if err := conn.SetDeadline(deadline); err != nil {
		return "", err
	}
	transport, channels, requests, err := ssh.NewClientConn(conn, address, &ssh.ClientConfig{
		User:            s.User,
		Auth:            []ssh.AuthMethod{ssh.PublicKeys(signer)},
		HostKeyCallback: checkHost,
	})
	if err != nil {
		return "", err
	}
	client := ssh.NewClient(transport, channels, requests)
	defer client.Close()
	session, err := client.NewSession()
	if err != nil {
		return "", err
	}
	defer session.Close()
	output, err := session.Output("uptime")
	return strings.TrimSpace(string(output)), err
}
