document.addEventListener('DOMContentLoaded', () => {
    const form = document.getElementById('leadForm');
    if (!form) return;

    const successModal = document.getElementById('successModal');
    const closeModalBtn = successModal ? successModal.querySelector('.close-modal') : null;
    const errorText = document.getElementById('formError');

    if (closeModalBtn) {
        closeModalBtn.onclick = () => {
            successModal.style.display = 'none';
        };
    }

    if (successModal) {
        successModal.onclick = (e) => {
            if (e.target === successModal) {
                successModal.style.display = 'none';
            }
        };
    }

    form.addEventListener('submit', async (e) => {
        e.preventDefault();

        const name = document.getElementById('nameInput').value;
        const phone = document.getElementById('phoneInput').value;
        const description = document.getElementById('descInput').value;

        if (errorText) errorText.style.display = 'none';

        const btn = form.querySelector('button[type="submit"]');
        const originalText = btn.textContent;
        btn.textContent = 'Отправка...';
        btn.disabled = true;

        try {
            const response = await fetch('http://localhost:8080/api/lead', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json'
                },
                body: JSON.stringify({ name, phone, description })
            });

            const data = await response.json();

            if (response.ok) {
                if (successModal) {
                    successModal.style.display = 'flex';
                }
                form.reset();
            } else {
                if (errorText) {
                    errorText.textContent = 'Ошибка: ' + (data.error || 'Не удалось отправить заявку');
                    errorText.style.display = 'block';
                }
            }
        } catch (error) {
            console.error('Ошибка сети:', error);
            if (errorText) {
                errorText.textContent = 'Сервер недоступен. Попробуйте позже.';
                errorText.style.display = 'block';
            }
        } finally {
            btn.textContent = originalText;
            btn.disabled = false;
        }
    });
});