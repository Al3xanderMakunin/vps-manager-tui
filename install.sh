#!/bin/bash
# ============================================================ #
# ==        Установщик фреймворка «VPS Manager» v1.0             == #
# ============================================================ #
#
# Этот скрипт — просто "загрузчик". Его единственная задача —
# скачать последнюю версию фреймворка и запустить его
# собственный установщик.
#
set -e

# --- Настройки (можно вынести, но для простоты оставим здесь) ---
REPO_OWNER="Al3xanderMakunin"
REPO_NAME="vps-manager-tui"
REPO_URL="https://github.com/${REPO_OWNER}/${REPO_NAME}"

# --- Цвета ---
C_RESET='\033[0m'; C_CYAN='\033[0;36m'; C_RED='\033[0;31m'; C_GREEN='\033[0;32m';

# --- Проверка на root ---
if [[ $EUID -ne 0 ]]; then
    echo -e "${C_RED}[✗] Этот установщик должен быть запущен от имени root или через sudo.${C_RESET}"
    exit 1
fi

echo -e "${C_CYAN}[i] Запускаю загрузчик VPS Manager...${C_RESET}"

# --- Скачивание архива ---
if ! RELEASE_URL=$(curl -fsSL --connect-timeout 8 --max-time 12 \
    -o /dev/null -w '%{url_effective}' "${REPO_URL}/releases/latest"); then
    echo -e "${C_RED}[✗] Не удалось получить последний релиз GitHub.${C_RESET}"
    exit 1
fi
RELEASE_TAG="${RELEASE_URL##*/}"
if [[ "$RELEASE_URL" != "${REPO_URL}/releases/tag/${RELEASE_TAG}" ||
    ! "$RELEASE_TAG" =~ ^v?[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
    echo -e "${C_RED}[✗] Не удалось определить тег последнего релиза.${C_RESET}"
    exit 1
fi

REPO_ARCHIVE_URL="${REPO_URL}/archive/refs/tags/${RELEASE_TAG}.tar.gz"
TEMP_DIR=$(mktemp -d /tmp/vps_manager_bootstrap.XXXXXX)

echo -e "${C_CYAN}[i] Скачиваю релиз ${RELEASE_TAG}...${C_RESET}"
if ! curl -sL --fail -o "${TEMP_DIR}/vps-manager.tar.gz" "$REPO_ARCHIVE_URL"; then
    echo -e "${C_RED}[✗] Не удалось скачать архив. Проверьте интернет или доступность репозитория.${C_RESET}"
    rm -rf "$TEMP_DIR"
    exit 1
fi

# --- Распаковка ---
echo -e "${C_CYAN}[i] Распаковываю файлы...${C_RESET}"
if ! tar -xzf "${TEMP_DIR}/vps-manager.tar.gz" -C "$TEMP_DIR" --strip-components=1; then
    echo -e "${C_RED}[✗] Не удалось распаковать архив.${C_RESET}"
    rm -rf "$TEMP_DIR"
    exit 1
fi

# --- Запуск внутреннего установщика ---
if [[ ! -f "${TEMP_DIR}/version.txt" ]] ||
    ! read -r ARCHIVE_VERSION < "${TEMP_DIR}/version.txt" ||
    [[ "$ARCHIVE_VERSION" != "${RELEASE_TAG#v}" ]]; then
    echo -e "${C_RED}[✗] Версия в архиве не совпадает с релизом ${RELEASE_TAG}.${C_RESET}"
    rm -rf "$TEMP_DIR"
    exit 1
fi

INSTALL_SCRIPT="${TEMP_DIR}/vps-manager.sh"
if [[ -f "$INSTALL_SCRIPT" ]]; then
    echo -e "${C_GREEN}[✓] Файлы готовы. Передаю управление основному установщику...${C_RESET}"
    echo "------------------------------------------------------"
    # Запускаем основной скрипт с аргументом 'install'
    bash "$INSTALL_SCRIPT" install
else
    echo -e "${C_RED}[✗] Критическая ошибка: главный файл vps-manager.sh не найден в архиве!${C_RESET}"
    rm -rf "$TEMP_DIR"
    exit 1
fi

# --- Очистка ---
rm -rf "$TEMP_DIR"
