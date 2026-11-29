#!/bin/bash
# ============================================================ #
# ==                МОДУЛЬ ДИАГНОСТИКИ                      == #
# ============================================================ #
#
# Отвечает за просмотр журнала VPS Manager.
#  ( РОДИТЕЛЬ | КЛАВИША | НАЗВАНИЕ | ФУНКЦИЯ | ПОРЯДОК | ГРУППА | ОПИСАНИЕ )
# @menu.manifest
#
# @item( main | 5 | 📜 Диагностика и журналы | show_diagnostics_menu | 30 | 2 | Быстрый просмотр журнала VPS Manager. )
#

[[ "${BASH_SOURCE[0]}" == "${0}" ]] && exit 1 # Защита от прямого запуска

# ============================================================ #
#                  ВСПОМОГАТЕЛЬНЫЕ ФУНКЦИИ                     #
# ============================================================ #
# --- Меню журналов ---
show_diagnostics_menu() {
    enable_graceful_ctrlc
    while true; do
        clear
        menu_header "📜 Диагностика и журналы"
        printf_description "Быстрый просмотр журнала VPS Manager (выйти: CTRL+C)."
        echo ""; printf_menu_option "1" "📒 Журнал «VPS Manager»"
        echo ""; printf_menu_option "b" "🔙 Назад"; print_separator "-" 60
        local choice; choice=$(safe_read "Выберите журнал" "") || break
        case "$choice" in
            1) view_logs_realtime "$LOGFILE" "VPS Manager" ;;
            [bB]) break ;;
        esac
    done
    disable_graceful_ctrlc
}
