#!/bin/bash
# @menu.manifest
# @item( main | t | 🤖 Telegram-бот | show_vps_manager_bot_menu | 56 | 3 | Подключение бота, настройка уведомлений и проверка службы. )

[[ "${BASH_SOURCE[0]}" == "${0}" ]] && exit 1

show_vps_manager_bot_menu() {
    local choice action
    while true; do
        printf '\nTelegram-бот VPS Manager\n\n'
        printf '%s\n' '1. Подключить бота или сменить токен' \
            '2. Настроить уведомления' '3. Отправить тестовое уведомление' \
            '4. Показать состояние службы' '5. Отключить бота и удалить токен' \
            '0. Назад'
        read -r -p 'Выберите действие: ' choice || return 0
        case "$choice" in
            1) action=setup ;;
            2) action=notifications ;;
            3) action=test ;;
            4) action=status ;;
            5)
                ask_yes_no "Отключить бота и удалить локальные настройки? (y/n): " "n" || continue
                action=remove
                ;;
            0) return 0 ;;
            *) continue ;;
        esac
        if ! command -v python3 >/dev/null; then
            source "${SCRIPT_DIR}/modules/core/dependencies.sh"
            ensure_dependency python3 || { printf_error "Требуется Python 3.8 или новее."; continue; }
        fi
        if ! python3 -I -c 'import sys; sys.exit(sys.version_info < (3, 8))'; then
            printf_error "Требуется Python 3.8 или новее."
            continue
        fi
        run_cmd python3 -I "${SCRIPT_DIR}/modules/bot_vps_manager/bot.py" "$action" "$REPO_URL"
    done
}
