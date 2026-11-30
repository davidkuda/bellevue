const root = document.documentElement;

function restoreThemeControl() {
	const theme = root.dataset.theme === "dark" ? "dark" : "light";
	document
		.querySelectorAll('.preferences input[name="theme"]')
		.forEach((option) => {
			option.checked = option.value === theme;
		});
}

document.addEventListener("change", (event) => {
	const option = event.target;
	if (option.matches('.preferences input[name="theme"]')) {
		root.dataset.theme = option.value;
		localStorage.setItem("theme", option.value);
	}
});

document.addEventListener("htmx:afterRequest", (event) => {
	const group = event.target;
	if (!group.matches("[data-invoice-preference]")) return;

	const saved = event.detail.xhr.status === 204;
	group.querySelectorAll('input[type="radio"]').forEach((option) => {
		if (saved) {
			option.defaultChecked = option.checked;
		} else {
			option.checked = option.defaultChecked;
		}
	});

	const status = group.querySelector('[role="status"]');
	status.textContent = saved ? status.dataset.saved : status.dataset.error;
});

restoreThemeControl();
window.addEventListener("pageshow", restoreThemeControl);
document.addEventListener("htmx:load", (event) => {
	if (event.target.matches("main")) {
		restoreThemeControl();
	}
});
document.addEventListener("htmx:historyRestore", restoreThemeControl);
