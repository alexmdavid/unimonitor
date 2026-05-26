document.addEventListener('DOMContentLoaded', function () {
    const closeButtons = document.querySelectorAll('.flash');
    closeButtons.forEach(function (alert) {
        setTimeout(() => alert.style.opacity = '0', 5000);
    });

    const currentPath = window.location.pathname;
    const navLinks = document.querySelectorAll('.sidebar nav a');

    navLinks.forEach(function (link) {
        const href = link.getAttribute('href');
        if (!href) return;

        if (currentPath === href || (href !== '/' && currentPath.startsWith(href))) {
            link.classList.add('active');
            link.setAttribute('aria-current', 'page');
        }
    });
});
