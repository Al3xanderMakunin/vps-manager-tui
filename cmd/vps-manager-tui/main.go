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
	var languageFlag string
	command := &cobra.Command{
		Use:           "vps-manager-tui",
		Short:         "Управление VPS по SSH",
		Version:       version,
		SilenceUsage:  true,
		SilenceErrors: true,
		Args:          cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			start := func(lang language) (*model, error) {
				path := configPath
				if path == "" {
					dir, err := os.UserConfigDir()
					if err != nil {
						return nil, err
					}
					path = filepath.Join(dir, "vps-manager-tui", "servers.json")
				}
				servers, err := loadServers(path, lang)
				if err != nil {
					return nil, fmt.Errorf(lang.text("загрузка настроек: %w", "load settings: %w"), err)
				}
				model := newModel(path, servers, nerdIcons, lang)
				model.bashManager = bashManager
				model.logPath = logPath
				return model, nil
			}
			var initial tea.Model
			var picker *languagePicker
			switch lang := language(languageFlag); lang {
			case "":
				picker = &languagePicker{selected: russian, start: start}
				initial = picker
			case russian, english:
				model, err := start(lang)
				if err != nil {
					return err
				}
				initial = model
			default:
				return fmt.Errorf("use --lang ru or --lang en / укажите --lang ru или --lang en")
			}
			_, err := tea.NewProgram(initial, tea.WithContext(cmd.Context())).Run()
			if err != nil {
				return err
			}
			if picker != nil {
				return picker.err
			}
			return nil
		},
	}
	command.Flags().StringVar(&configPath, "config", "", "Путь к JSON-файлу серверов")
	command.Flags().BoolVar(&nerdIcons, "nerd-icons", false, "Показывать иконки Nerd Fonts")
	command.Flags().StringVar(&bashManager, "bash-manager", "", "Путь к vps-manager.sh для локальных сценариев")
	command.Flags().StringVar(&logPath, "log-file", defaultLogPath, "Путь к журналу VPS Manager")
	command.Flags().StringVar(&languageFlag, "lang", "", "Язык интерфейса / Interface language (ru, en)")
	if err := command.Execute(); err != nil {
		slog.Error("VPS Manager", "error", err)
		os.Exit(1)
	}
}
