const status = document.getElementById('copy-status');

if (navigator.clipboard) {
  for (const button of document.querySelectorAll('[data-copy]')) {
    button.hidden = false;
    button.addEventListener('click', async () => {
      const command = document.getElementById(button.dataset.copy);
      try {
        await navigator.clipboard.writeText(command.textContent);
        status.textContent = status.dataset.success;
      } catch {
        status.textContent = status.dataset.error;
      }
    });
  }
}
