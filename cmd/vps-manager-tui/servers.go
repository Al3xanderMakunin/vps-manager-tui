package main

import (
	"bytes"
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

func validPort(value string, lang language) error {
	port, err := strconv.Atoi(value)
	if err != nil || port < 1 || port > 65535 {
		return errors.New(lang.text("Введите порт от 1 до 65535", "Enter a port from 1 to 65535"))
	}
	return nil
}

func loadServers(path string, lang language) ([]server, error) {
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
		if err := validPort(s.Port, lang); err != nil || s.Name == "" || s.Host == "" || s.User == "" || s.Key == "" {
			return nil, fmt.Errorf(lang.text("неполная или некорректная запись сервера №%d", "incomplete or invalid server entry #%d"), i+1)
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

func uptime(s server, lang language) (string, error) {
	return runSSH(s, "uptime", lang)
}

type sshOutput struct {
	buffer    bytes.Buffer
	truncated bool
}

func (b *sshOutput) Write(p []byte) (int, error) {
	const limit = 64 * 1024
	keep := min(len(p), limit-b.buffer.Len())
	b.buffer.Write(p[:keep])
	b.truncated = b.truncated || keep < len(p)
	return len(p), nil
}

func runSSH(s server, command string, lang language) (string, error) {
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
		return "", fmt.Errorf(lang.text("чтение ключа SSH: %w", "read SSH key: %w"), err)
	}
	checkHost, err := knownhosts.New(filepath.Join(home, ".ssh", "known_hosts"))
	if err != nil {
		return "", fmt.Errorf(lang.text("чтение known_hosts: %w", "read known_hosts: %w"), err)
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
	var output, stderr sshOutput
	session.Stdout, session.Stderr = &output, &stderr
	err = session.Run(command)
	result := strings.TrimSpace(output.buffer.String())
	if details := strings.TrimSpace(stderr.buffer.String()); details != "" {
		result = strings.TrimSpace(result + "\n\n" + details)
	}
	result = strings.ToValidUTF8(result, "�")
	if output.truncated || stderr.truncated {
		result += "\n" + lang.text("… вывод сокращён", "… output truncated")
	}
	return result, err
}
