package main

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	tea "charm.land/bubbletea/v2"
	"github.com/spf13/cobra"
)

var version = "dev"

func main() {
	var configPath string
	var nerdIcons bool
	var bashManager string
	var logPath string
	command := &cobra.Command{
		Use:           "vps-manager-tui",
		Short:         "Управление VPS по SSH",
		Version:       version,
		SilenceUsage:  true,
		SilenceErrors: true,
		Args:          cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if configPath == "" {
				dir, err := os.UserConfigDir()
				if err != nil {
					return err
				}
				configPath = filepath.Join(dir, "vps-manager-tui", "servers.json")
			}
			servers, err := loadServers(configPath)
			if err != nil {
				return fmt.Errorf("загрузка настроек: %w", err)
			}
			model := newModel(configPath, servers, nerdIcons)
			model.bashManager = bashManager
			model.logPath = logPath
			_, err = tea.NewProgram(model, tea.WithContext(cmd.Context())).Run()
			return err
		},
	}
	command.Flags().StringVar(&configPath, "config", "", "Путь к JSON-файлу серверов")
	command.Flags().BoolVar(&nerdIcons, "nerd-icons", false, "Показывать иконки Nerd Fonts")
	command.Flags().StringVar(&bashManager, "bash-manager", "", "Путь к vps-manager.sh для локальных сценариев")
	command.Flags().StringVar(&logPath, "log-file", defaultLogPath, "Путь к журналу VPS Manager")
	if err := command.Execute(); err != nil {
		slog.Error("Ошибка VPS Manager", "error", err)
		os.Exit(1)
	}
}
