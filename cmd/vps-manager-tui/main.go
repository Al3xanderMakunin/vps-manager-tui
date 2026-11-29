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
			_, err = tea.NewProgram(newModel(configPath, servers, nerdIcons), tea.WithContext(cmd.Context())).Run()
			return err
		},
	}
	command.Flags().StringVar(&configPath, "config", "", "Путь к JSON-файлу серверов")
	command.Flags().BoolVar(&nerdIcons, "nerd-icons", false, "Показывать иконки Nerd Fonts")
	if err := command.Execute(); err != nil {
		slog.Error("Ошибка VPS Manager", "error", err)
		os.Exit(1)
	}
}
