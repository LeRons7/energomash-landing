const API_URL = 'http://localhost:8080';

const loginBlock = document.getElementById('loginBlock');
const adminBlock = document.getElementById('adminBlock');
const loginError = document.getElementById('loginError');
const uploadError = document.getElementById('uploadError');

async function checkSession() {
    try {
        const res = await fetch(`${API_URL}/admin/photos/0`, {
            method: 'DELETE',
            credentials: 'include'
        });

        if (res.status !== 401) {
            loginBlock.classList.add('hidden');
            adminBlock.classList.remove('hidden');
            loadPhotos();
        }
    } catch (e) {
        console.error("Сервер недоступен при проверке сессии:", e);
    }
}

checkSession();

const loginBtn = document.getElementById('loginBtn');
if (loginBtn) {
    loginBtn.addEventListener('click', async (e) => {
        e.preventDefault();
        
        const user = document.getElementById('username').value;
        const pass = document.getElementById('password').value;
        loginError.classList.add('hidden');

        try {
            const res = await fetch(`${API_URL}/login`, {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ username: user, password: pass }),
                credentials: 'include'
            });

            if (res.ok) {
                loginBlock.classList.add('hidden');
                adminBlock.classList.remove('hidden');
                loadPhotos(); 
            } else {
                loginError.textContent = 'Неверный логин или пароль';
                loginError.classList.remove('hidden');
            }
        } catch (err) {
            loginError.textContent = 'Ошибка сети. Сервер запущен?';
            loginError.classList.remove('hidden');
        }
    });
}

const uploadBtn = document.getElementById('uploadBtn');
if (uploadBtn) {
    uploadBtn.addEventListener('click', async (e) => {
        e.preventDefault();
        
        const fileInput = document.getElementById('photoInput');

        if (!fileInput.files || fileInput.files.length === 0) {
            uploadError.textContent = 'Пожалуйста, выберите файл!';
            uploadError.classList.remove('hidden');
            return;
        }

        const formData = new FormData();
        formData.append('photo', fileInput.files[0]);
        uploadError.classList.add('hidden');

        const originalText = uploadBtn.textContent;
        uploadBtn.textContent = 'Загрузка...';
        uploadBtn.disabled = true;

        try {
            const res = await fetch(`${API_URL}/admin/photos`, {
                method: 'POST',
                body: formData,
                credentials: 'include'
            });

            if (res.ok) {
                fileInput.value = '';
                loadPhotos();
            } else if (res.status === 401) {
                alert('Сессия истекла (возможно, вы перезапустили сервер). Войдите заново.');
                location.reload();
            } else {
                let errText = 'Неизвестная ошибка';
                try {
                    const errorData = await res.json();
                    errText = errorData.error || errText;
                } catch (jsonErr) {}
                
                uploadError.textContent = 'Ошибка: ' + errText;
                uploadError.classList.remove('hidden');
            }
        } catch (err) {
            uploadError.textContent = 'Ошибка сети при загрузке.';
            uploadError.classList.remove('hidden');
        } finally {
            uploadBtn.textContent = originalText;
            uploadBtn.disabled = false;
        }
    });
}

async function loadPhotos() {
    const container = document.getElementById('photoList');
    if (!container) return;
    
    container.innerHTML = '<p>Загрузка...</p>';

    try {
        const res = await fetch(`${API_URL}/api/photos`);
        const photos = await res.json();

        container.innerHTML = ''; 

        if (photos.length === 0) {
            container.innerHTML = '<p>Пока нет загруженных фото.</p>';
            return;
        }

        photos.forEach(p => {
            const card = document.createElement('div');
            card.className = 'photo-card';
            card.id = `photo-${p.id}`;
            card.innerHTML = `
                <img src="${API_URL}/uploads/${p.filename}" alt="Фото">
                <button type="button" class="btn btn-red" onclick="deletePhoto(${p.id})" style="width: 100%; padding: 8px; margin-top: 5px;">Удалить</button>
            `;
            container.appendChild(card);
        });
    } catch (err) {
        container.innerHTML = '<p class="error-msg">Ошибка загрузки списка фото.</p>';
    }
}

window.deletePhoto = async function(id) {
    if (!confirm('Вы уверены, что хотите удалить это фото?')) return;

    try {
        const res = await fetch(`${API_URL}/admin/photos/${id}`, {
            method: 'DELETE',
            credentials: 'include'
        });

        if (res.ok) {
            const cardToRemove = document.getElementById(`photo-${id}`);
            if (cardToRemove) cardToRemove.remove();

            const container = document.getElementById('photoList');
            if (container.children.length === 0) {
                container.innerHTML = '<p>Пока нет загруженных фото.</p>';
            }
        } else if (res.status === 401) {
            alert('Сессия истекла. Пожалуйста, войдите заново.');
            location.reload();
        } else {
            alert('Не удалось удалить фото.');
        }
    } catch (err) {
        alert('Ошибка сети при удалении.');
    }
};

const logoutBtn = document.getElementById('logoutBtn');
if (logoutBtn) {
    logoutBtn.addEventListener('click', (e) => {
        e.preventDefault();
        location.reload(); 
    });
}
