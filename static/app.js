const isTouchDevice = 'ontouchstart' in window || navigator.maxTouchPoints;

if (isTouchDevice) {
    document.querySelectorAll('.cursor, .cursor-follower, #cursor-trail').forEach(el => {
        el.style.display = 'none';
    });
    
    document.querySelectorAll('*').forEach(el => {
        el.style.cursor = 'auto';
    });
}

const cursor = document.querySelector('.cursor');
const cursorFollower = document.querySelector('.cursor-follower');
const cursorTrailContainer = document.getElementById('cursor-trail');
let trailParticles = [];
let lastX = 0;
let lastY = 0;

const particleColors = [
    'var(--primary-light)',
    'var(--primary-lighter)',
    'var(--secondary)'
];

document.addEventListener('mousemove', (e) => {
    if (isTouchDevice) return;
    
    cursor.style.left = `${e.clientX}px`;
    cursor.style.top = `${e.clientY}px`;
    cursorFollower.style.left = `${e.clientX}px`;
    cursorFollower.style.top = `${e.clientY}px`;
    
    lastX = e.clientX;
    lastY = e.clientY;
    
    createParticle();
    if (Math.random() > 0.7) createParticle();
});

function createParticle() {
    if (isTouchDevice) return;
    
    const particle = document.createElement('div');
    particle.className = 'cursor-trail-particle';
    
    const size = Math.random() * 2 + 6;
    const x = lastX + (Math.random() * 12 - 6);
    const y = lastY + (Math.random() * 12 - 6);
    
    Object.assign(particle.style, {
        width: `${size}px`,
        height: `${size}px`,
        left: `${x}px`,
        top: `${y}px`,
        background: particleColors[Math.floor(Math.random() * particleColors.length)],
        opacity: '0.8'
    });
    
    cursorTrailContainer.appendChild(particle);
    
    trailParticles.push({
        element: particle,
        x, y,
        vx: (Math.random() - 0.5) * 2.5,
        vy: (Math.random() - 0.5) * 2.5,
        life: 100
    });
}

function animateParticles() {
    trailParticles.forEach((p, index) => {
        p.life -= 3;
        
        if (p.life <= 0) {
            p.element.remove();
            trailParticles.splice(index, 1);
        } else {
            p.element.style.opacity = (p.life / 100) * 0.8;
            p.x += p.vx;
            p.y += p.vy;
            p.vx *= 0.96;
            p.vy *= 0.96;
            
            p.element.style.left = `${p.x}px`;
            p.element.style.top = `${p.y}px`;
        }
    });
    
    requestAnimationFrame(animateParticles);
}

animateParticles();

document.querySelectorAll('a, button, .faq-question').forEach(el => {
    el.addEventListener('mouseenter', () => {
        if (isTouchDevice) return;
        cursor.classList.add('active');
        cursorFollower.classList.add('active');
    });
    
    el.addEventListener('mouseleave', () => {
        if (isTouchDevice) return;
        cursor.classList.remove('active');
        cursorFollower.classList.remove('active');
    });
});

const burger = document.getElementById('burger');
const navMenu = document.getElementById('nav-menu');

burger.addEventListener('click', () => {
    burger.classList.toggle('active');
    navMenu.classList.toggle('active');
    document.body.style.overflow = navMenu.classList.contains('active') ? 'hidden' : '';
});

document.querySelectorAll('#nav-menu a').forEach(link => {
    link.addEventListener('click', () => {
        burger.classList.remove('active');
        navMenu.classList.remove('active');
        document.body.style.overflow = '';
    });
});

document.addEventListener('click', (e) => {
    if (!navMenu.contains(e.target) && !burger.contains(e.target) && navMenu.classList.contains('active')) {
        burger.classList.remove('active');
        navMenu.classList.remove('active');
        document.body.style.overflow = '';
    }
});

function createBackgroundEffects() {
    const particlesContainer = document.getElementById('particles');
    const glowDotsContainer = document.getElementById('glow-dots');
    
    for (let i = 0; i < 50; i++) {
        const particle = document.createElement('div');
        particle.className = 'particle';
        
        Object.assign(particle.style, {
            width: `${Math.random() * 3 + 1}px`,
            height: particle.style.width,
            left: `${Math.random() * 100}%`,
            top: `${Math.random() * 100}%`,
            animationDuration: `${Math.random() * 20 + 10}s`,
            animationDelay: `${Math.random() * 10}s`,
            opacity: Math.random() * 0.1 + 0.05,
            background: ['var(--primary)', 'var(--primary-light)', 'var(--secondary)'][Math.floor(Math.random() * 3)]
        });
        
        particlesContainer.appendChild(particle);
    }
    
    for (let i = 0; i < 30; i++) {
        const dot = document.createElement('div');
        dot.className = 'glow-dot';
        
        Object.assign(dot.style, {
            left: `${Math.random() * 100}%`,
            top: `${Math.random() * 100}%`,
            animationDelay: `${Math.random() * 8}s`,
            background: ['var(--primary)', 'var(--primary-light)', 'var(--secondary)'][Math.floor(Math.random() * 3)]
        });
        
        glowDotsContainer.appendChild(dot);
    }
}

createBackgroundEffects();

document.querySelectorAll('.faq-item').forEach(item => {
    const question = item.querySelector('.faq-question');
    
    question.addEventListener('click', () => {
        item.classList.toggle('active');
        
        document.querySelectorAll('.faq-item').forEach(otherItem => {
            if (otherItem !== item && otherItem.classList.contains('active')) {
                otherItem.classList.remove('active');
            }
        });
    });
});

function isValidUrl(string) {
    try {
        new URL(string);
        return string.startsWith('http://') || string.startsWith('https://');
    } catch (_) {
        return false;
    }
}

const extractBtn = document.getElementById('extract-btn');
const downloadBtn = document.getElementById('download-btn');
const resultsBody = document.getElementById('results-body');
const urlInput = document.querySelector('.url-input');

extractBtn.addEventListener('click', async () => {
    const url = urlInput.value.trim();
    
    if (!isValidUrl(url)) {
        urlInput.classList.add('invalid');
        setTimeout(() => urlInput.classList.remove('invalid'), 500);
        alert('Пожалуйста, введите корректный URL (например, https://example.com)');
        return;
    }
    
    extractBtn.textContent = 'Идет анализ...';
    extractBtn.disabled = true;
    resultsBody.innerHTML = '<tr><td colspan="4" class="loading-message">Загрузка данных...</td></tr>';
    
    try {
        const response = await fetch(`/scrape?url=${encodeURIComponent(url)}`, {
            headers: { 'Accept': 'application/json' }
        });
        
        if (!response.ok) {
            throw new Error(`Ошибка сервера: ${response.status}`);
        }
        
        const contentType = response.headers.get('content-type');
        
        if (contentType.includes('application/json')) {
            const data = await response.json();
            displayResults(data);
        } else {
            throw new Error('Неожиданный формат ответа');
        }
    } catch (error) {
        console.error('Error:', error);
        resultsBody.innerHTML = `<tr><td colspan="4" class="error-message">Ошибка: ${error.message}</td></tr>`;
    } finally {
        extractBtn.textContent = 'Извлечь данные';
        extractBtn.disabled = false;
    }
});

function displayResults(data) {
    resultsBody.innerHTML = '';
    
    if (!data || data.length === 0) {
        resultsBody.innerHTML = '<tr><td colspan="4" class="no-data">Не удалось извлечь данные</td></tr>';
        return;
    }
    
    data.forEach(item => {
        const row = document.createElement('tr');
        row.innerHTML = `
            <td>${item.Type || item.type || ''}</td>
            <td>${item.Tag || item.tag || ''}</td>
            <td>${item.Text || item.text || ''}</td>
            <td>${item.URL || item.url || ''}</td>
        `;
        resultsBody.appendChild(row);
    });
    
    downloadBtn.style.display = 'inline-block';
}

downloadBtn.addEventListener('click', () => {
    const url = urlInput.value.trim();
    if (!isValidUrl(url)) {
        alert('Пожалуйста, сначала введите корректный URL');
        return;
    }
    
    const iframe = document.createElement('iframe');
    iframe.style.display = 'none';
    iframe.src = `/scrape?url=${encodeURIComponent(url)}`;
    document.body.appendChild(iframe);
    setTimeout(() => document.body.removeChild(iframe), 1000);
});

document.querySelectorAll('a[href^="#"]').forEach(anchor => {
    anchor.addEventListener('click', function(e) {
        e.preventDefault();
        const targetId = this.getAttribute('href');
        if (targetId === '#') return;
        
        const target = document.querySelector(targetId);
        if (target) {
            window.scrollTo({
                top: target.offsetTop - 80,
                behavior: 'smooth'
            });
        }
    });
});

function initScrollAnimations() {
    const animate = () => {
        document.querySelectorAll('.feature-card, .step, .testimonial-card, .use-case-card').forEach(el => {
            const rect = el.getBoundingClientRect();
            if (rect.top < window.innerHeight * 0.75) {
                el.style.opacity = '1';
                el.style.transform = 'translateY(0)';
            }
        });
    };
    
    document.querySelectorAll('.feature-card, .step, .testimonial-card, .use-case-card').forEach(el => {
        el.style.opacity = '0';
        el.style.transform = 'translateY(20px)';
        el.style.transition = 'opacity 0.5s ease, transform 0.5s ease';
    });
    
    window.addEventListener('scroll', animate);
    window.addEventListener('load', animate);
}

initScrollAnimations();