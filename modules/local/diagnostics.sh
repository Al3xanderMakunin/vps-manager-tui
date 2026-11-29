#!/bin/bash
# ============================================================ #
# ==                МОДУЛЬ ДИАГНОСТИКИ                      == #
# ============================================================ #
#
# Отвечает за просмотр журналов и управление Docker.
#  ( РОДИТЕЛЬ | КЛАВИША | НАЗВАНИЕ | ФУНКЦИЯ | ПОРЯДОК | ГРУППА | ОПИСАНИЕ )
# @menu.manifest
#
# @item( main | 5 | 📜 Диагностика и журналы ${C_YELLOW}(VPS Manager, Панель, Узел, Бот)${C_RESET} | show_diagnostics_menu | 30 | 2 | Быстрый просмотр журналов основных компонентов системы. )
#

[[ "${BASH_SOURCE[0]}" == "${0}" ]] && exit 1 # Защита от прямого запуска

# ============================================================ #
#                  ВСПОМОГАТЕЛЬНЫЕ ФУНКЦИИ                     #
# ============================================================ #
# --- Меню журналов ---
show_diagnostics_menu() {
    enable_graceful_ctrlc
    while true; do
        run_module core/state_scanner scan_remnawave_state
        clear
        menu_header "📜 Диагностика и журналы"
        printf_description "Быстрый просмотр журналов основных компонентов системы (выйти: CTRL+C)."
        echo ""; printf_menu_option "1" "📒 Журнал «VPS Manager»"
        if [[ "$SERVER_TYPE" == *"Панель"* ]]; then printf_menu_option "2" "📊 Журналы панели управления"; fi
        if [[ "$SERVER_TYPE" == *"Узел"* ]]; then printf_menu_option "3" "📡 Журналы узла"; fi
        if [ "${BOT_DETECTED:-0}" -eq 1 ]; then printf_menu_option "4" "🤖 Журналы бота"; fi
        echo ""; printf_menu_option "b" "🔙 Назад"; print_separator "-" 60
        local choice; choice=$(safe_read "Выберите журнал" "") || break
        case "$choice" in
            1) view_logs_realtime "$LOGFILE" "VPS Manager" ;;
            2) if [[ "$SERVER_TYPE" == *"Панель"* ]]; then view_docker_logs "$PANEL_NODE_PATH" "Панели"; else printf_error "Панель управления не обнаружена."; fi;;
            3) if [[ "$SERVER_TYPE" == *"Узел"* ]]; then view_docker_logs "$PANEL_NODE_PATH" "Узла"; else printf_error "Узел не обнаружен."; fi;;
            4) if [ "${BOT_DETECTED:-0}" -eq 1 ]; then view_docker_logs "${BOT_PATH}/docker-compose.yml" "Бота"; else printf_error "Бота нет."; fi;;
            [bB]) break ;;
        esac
    done
    disable_graceful_ctrlc
}
