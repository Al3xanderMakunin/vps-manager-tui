#!/bin/bash
# @menu.manifest
# @item( main | 7 | 📎 Мои Bash-скрипты | show_custom_scripts_menu | 45 | 2 | Добавление Bash-скриптов по ссылке и запуск сохранённых копий. )

[[ "${BASH_SOURCE[0]}" == "${0}" ]] && exit 1

_CUSTOM_SCRIPTS_DIR="/etc/vps-manager/custom_scripts"

_custom_scripts_add() (
    local name url temp_file
    name=$(safe_read "Название скрипта") || return
    [[ -n "$name" ]] || return
    if [[ "$name" == */* || "$name" == *[[:cntrl:]]* ]]; then
        printf_error "Название не должно содержать косую черту или управляющие символы."
        return 1
    fi

    url=$(safe_read "Прямая ссылка на Bash-скрипт (HTTP или HTTPS)") || return
    [[ -n "$url" ]] || return
    if [[ ! "$url" =~ ^https?://[^[:space:][:cntrl:]]+$ ]]; then
        printf_error "Укажите прямую ссылку, начинающуюся с https:// или http://."
        return 1
    fi

    if [[ -e "$_CUSTOM_SCRIPTS_DIR/script-$name" ]]; then
        printf_error "Скрипт с таким названием уже сохранён."
        return 1
    fi

    temp_file=$(mktemp -- "$_CUSTOM_SCRIPTS_DIR/.download.XXXXXXXX") || return 1
    trap 'rm -f -- "$temp_file"' EXIT
    if ! curl --disable --fail --silent --show-error --location \
        --proto '=http,https' --proto-redir '=http,https' --max-time 60 \
        --globoff --output "$temp_file" -- "$url"; then
        printf_error "Не удалось скачать скрипт."
        return 1
    fi
    if [[ ! -s "$temp_file" ]] || ! bash -n -- "$temp_file"; then
        printf_error "Скачанный файл пуст или содержит ошибки синтаксиса Bash."
        return 1
    fi

    if ! ln -T -- "$temp_file" "$_CUSTOM_SCRIPTS_DIR/script-$name"; then
        printf_error "Не удалось сохранить скрипт. Проверьте, свободно ли название."
        return 1
    fi
    printf_ok "Скрипт сохранён."
)

show_custom_scripts_menu() (
    umask 077
    if ! mkdir -p -- "$_CUSTOM_SCRIPTS_DIR"; then
        printf_error "Не удалось открыть хранилище скриптов."
        wait_for_enter
        return
    fi

    shopt -s nullglob
    local choice script name index count
    local -a scripts
    while true; do
        clear
        menu_header "📎 Мои Bash-скрипты"
        scripts=("$_CUSTOM_SCRIPTS_DIR"/script-*)
        count=${#scripts[@]}
        if (( count == 0 )); then
            printf_description "Сохранённых скриптов пока нет."
        fi
        for index in "${!scripts[@]}"; do
            name=${scripts[index]##*/script-}
            printf '   [%s] %s\n' "$((index + 1))" "$name"
        done
        printf_menu_option "+" "Добавить скрипт по ссылке"
        printf_menu_option "b" "Назад"

        choice=$(safe_read "Выберите пункт меню") || return
        case "$choice" in
            b|B) return ;;
            +)
                _custom_scripts_add || true
                wait_for_enter
                ;;
            *)
                if [[ ! "$choice" =~ ^[1-9][0-9]*$ || ${#choice} -gt ${#count} ||
                      "$choice" -gt "$count" ]]; then
                    printf_error "Выберите номер сохранённого скрипта."
                    wait_for_enter
                    continue
                fi
                script=${scripts[choice - 1]}
                name=${script##*/script-}
                printf 'Скрипт «%s» будет запущен от имени root.\n' "$name"
                if ask_yes_no "Запустить сохранённую копию?" "n"; then
                    if bash -- "$script"; then
                        printf_ok "Скрипт завершён."
                    else
                        printf_error "Скрипт завершился с кодом $?."
                    fi
                    wait_for_enter
                fi
                ;;
        esac
    done
)
