document.addEventListener("DOMContentLoaded", async function() {

    const stage = document.getElementById('carousel-stage');

    if (stage) {
        try {
            const response = await fetch('http://localhost:8080/api/photos');
            const photos = await response.json();

            if (photos && photos.length > 0) {
                stage.innerHTML = '';

                photos.forEach((photo, index) => {
                    const div = document.createElement('div');
                    div.className = 'carousel-item';
                    if (index === 0) div.classList.add('active');

                    div.innerHTML = `<img src="http://localhost:8080/uploads/${photo.filename}" alt="Работа">`;
                    stage.appendChild(div);
                });
            }
        } catch (e) {
            console.error("Не удалось загрузить фото с сервера", e);
        }
    }

    fetch('images/Blank_Map_-_RussiaFederalSubjects_2007-07.svg')
        .then(response => response.text())
        .then(data => {
            const container = document.getElementById('svg-container');
            if (!container) return;
            container.innerHTML = data;
            const svg = container.querySelector('svg');
            if (svg) svg.classList.add('map-image');
        })
        .catch(err => console.error('Ошибка загрузки карты:', err));

    const elementsToReveal = document.querySelectorAll(
        '.section-title, .section-subtitle-container, .service-row, .adv-item, ' +
        '.geo-stat-card, .carousel-3d-wrapper, .cta-text, .cta-form-wrapper, .map-container'
    );

    elementsToReveal.forEach(el => el.classList.add('reveal'));

    const observerOptions = {
        root: null,
        rootMargin: '0px 0px -50px 0px',
        threshold: 0.1
    };

    const observer = new IntersectionObserver((entries, observer) => {
        entries.forEach(entry => {
            if (entry.isIntersecting) {
                entry.target.classList.add('active');
            } else {
                entry.target.classList.remove('active');
            }
        });
    }, observerOptions);

    elementsToReveal.forEach(el => observer.observe(el));

    const counters = document.querySelectorAll('.geo-stat-number');
    const counterObserver = new IntersectionObserver((entries, obs) => {
        entries.forEach(entry => {
            if (entry.isIntersecting) {
                const el = entry.target;
                const text = el.textContent.trim();
                const match = text.match(/^(\d+)(.*)$/);

                if (match) {
                    const target = parseInt(match[1], 10);
                    const suffix = match[2];
                    let current = 0;
                    const step = Math.ceil(target / 60);

                    const timer = setInterval(() => {
                        current += step;
                        if (current >= target) {
                            current = target;
                            clearInterval(timer);
                        }
                        el.textContent = current + suffix;
                    }, 30);
                }
                obs.unobserve(el);
            }
        });
    }, { threshold: 0.5 });

    counters.forEach(c => counterObserver.observe(c));

    const geoCards = Array.from(document.querySelectorAll('.geo-stat-card'));
    const geoGrid = document.querySelector('.geo-stats-grid');

    if (geoCards.length && geoGrid) {
        let geoTimers = [];
        const clearGeoTimers = () => {
            geoTimers.forEach(t => clearTimeout(t));
            geoTimers = [];
        };

        const lightUpGeoCards = () => {
            clearGeoTimers();
            geoCards.forEach((card, index) => {
                const timer = setTimeout(() => {
                    card.classList.add('is-lit');
                }, index * 200);
                geoTimers.push(timer);
            });
        };

        const resetGeoCards = () => {
            clearGeoTimers();
            geoCards.forEach(card => card.classList.remove('is-lit'));
        };

        if ('IntersectionObserver' in window) {
            const geoCardsObserver = new IntersectionObserver((entries) => {
                entries.forEach(entry => {
                    if (entry.isIntersecting) lightUpGeoCards();
                    else resetGeoCards();
                });
            }, { threshold: 0.25, rootMargin: '0px 0px -40px 0px' });

            geoCardsObserver.observe(geoGrid);
        } else {
            const checkGeoScroll = () => {
                const rect = geoGrid.getBoundingClientRect();
                if (rect.top < window.innerHeight * 0.85 && rect.bottom > 0) lightUpGeoCards();
                else resetGeoCards();
            };
            window.addEventListener('scroll', checkGeoScroll, { passive: true });
            checkGeoScroll();
        }
    }

    const items = document.querySelectorAll('.carousel-item');
    const btnNext = document.getElementById('btn-next');
    const btnPrev = document.getElementById('btn-prev');

    if (!items.length || !btnNext || !btnPrev) return;

    let currentIndex = 0;

    function updateCarousel() {
        items.forEach(item => {
            item.classList.remove('active', 'next-1', 'next-2', 'prev-1', 'prev-2', 'hidden');
        });

        const total = items.length;

        for (let i = 0; i < total; i++) {
            let diff = i - currentIndex;

            if (diff < -Math.floor(total / 2)) diff += total;
            if (diff > Math.floor(total / 2)) diff -= total;

            if (diff === 0) {
                items[i].classList.add('active');
            } else if (diff === 1) {
                items[i].classList.add('next-1');
            } else if (diff === 2) {
                items[i].classList.add('next-2');
            } else if (diff === -1) {
                items[i].classList.add('prev-1');
            } else if (diff === -2) {
                items[i].classList.add('prev-2');
            } else {
                items[i].classList.add('hidden');
            }
        }
    }

    updateCarousel();

    btnNext.addEventListener('click', () => {
        currentIndex = (currentIndex + 1) % items.length;
        updateCarousel();
    });

    btnPrev.addEventListener('click', () => {
        currentIndex = (currentIndex - 1 + items.length) % items.length;
        updateCarousel();
    });

    items.forEach((item, index) => {
        item.addEventListener('click', () => {
            if (index !== currentIndex) {
                currentIndex = index;
                updateCarousel();
            }
        });
    });

});