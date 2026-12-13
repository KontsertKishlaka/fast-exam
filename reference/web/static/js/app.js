(function () {
    "use strict";

    const modal = document.getElementById("appModal");
    const modalHeader = document.getElementById("modalHeader");
    const modalIcon = document.getElementById("modalIcon");
    const modalTitle = document.getElementById("modalTitle");
    const modalText = document.getElementById("modalText");
    const modalOkBtn = document.getElementById("modalOkBtn");
    const modalCancelBtn = document.getElementById("modalCancelBtn");

    let pendingConfirmAction = null;

    const icons = {
        error: '<svg viewBox="0 0 24 24" width="22" height="22" fill="none" stroke="#111111" stroke-width="2"><circle cx="12" cy="12" r="10"/><line x1="15" y1="9" x2="9" y2="15"/><line x1="9" y1="9" x2="15" y2="15"/></svg>',
        warning: '<svg viewBox="0 0 24 24" width="22" height="22" fill="none" stroke="#111111" stroke-width="2"><path d="M12 3L2 20h20L12 3z"/><line x1="12" y1="9" x2="12" y2="14"/><circle cx="12" cy="17" r="1" fill="#111111"/></svg>',
        info: '<svg viewBox="0 0 24 24" width="22" height="22" fill="none" stroke="#111111" stroke-width="2"><circle cx="12" cy="12" r="10"/><line x1="12" y1="10" x2="12" y2="16"/><circle cx="12" cy="7" r="1" fill="#111111"/></svg>'
    };

    function showModal(type, title, text, onConfirm) {
        if (!modal) {
            return;
        }
        modalHeader.className = "modal-header modal-header-" + (type || "info");
        modalIcon.innerHTML = icons[type] || icons.info;
        modalTitle.textContent = title || "Информация";
        modalText.textContent = text || "";

        if (typeof onConfirm === "function") {
            pendingConfirmAction = onConfirm;
            modalCancelBtn.hidden = false;
            modalOkBtn.textContent = "Подтвердить";
        } else {
            pendingConfirmAction = null;
            modalCancelBtn.hidden = true;
            modalOkBtn.textContent = "ОК";
        }

        modal.showModal();
    }

    if (modalOkBtn) {
        modalOkBtn.addEventListener("click", function () {
            const action = pendingConfirmAction;
            pendingConfirmAction = null;
            modal.close();
            if (action) {
                action();
            }
        });
    }

    if (modalCancelBtn) {
        modalCancelBtn.addEventListener("click", function () {
            pendingConfirmAction = null;
            modal.close();
        });
    }

    const flashData = document.getElementById("flashData");
    if (flashData) {
        showModal(
            flashData.dataset.type,
            flashData.dataset.title,
            flashData.dataset.text
        );
    }

    const searchInput = document.getElementById("searchInput");
    const categorySelect = document.getElementById("categorySelect");
    const sortSelect = document.getElementById("sortSelect");
    const catalogContainer = document.getElementById("catalogContainer");

    let searchTimer = null;

    function loadCatalog() {
        if (!catalogContainer) {
            return;
        }
        const params = new URLSearchParams();
        if (searchInput && searchInput.value.trim() !== "") {
            params.set("q", searchInput.value.trim());
        }
        if (categorySelect && categorySelect.value !== "0") {
            params.set("category", categorySelect.value);
        }
        if (sortSelect && sortSelect.value !== "") {
            params.set("sort", sortSelect.value);
        }

        const url = "/catalog/items?" + params.toString();
        fetch(url)
            .then(function (resp) {
                if (!resp.ok) {
                    throw new Error("Не удалось обновить список товаров");
                }
                return resp.text();
            })
            .then(function (html) {
                catalogContainer.innerHTML = html;
                bindGuestCardClicks();
            })
            .catch(function (err) {
                showModal("error", "Ошибка", err.message);
            });
    }

    if (searchInput) {
        searchInput.addEventListener("input", function () {
            clearTimeout(searchTimer);
            searchTimer = setTimeout(loadCatalog, 180);
        });
    }

    if (categorySelect) {
        categorySelect.addEventListener("change", loadCatalog);
    }

    if (sortSelect) {
        sortSelect.addEventListener("change", loadCatalog);
    }

    function bindGuestCardClicks() {
        const guestCards = document.querySelectorAll('.product-card[data-guest="1"]');
        guestCards.forEach(function (card) {
            card.addEventListener("click", function (event) {
                event.preventDefault();
                showModal(
                    "info",
                    "Информация",
                    "В гостевом режиме нельзя открыть карточку и оформить заказ. Нажмите \"Войти\" в правом верхнем углу и укажите логин."
                );
            });
        });
    }
    bindGuestCardClicks();

    const loginForm = document.getElementById("loginForm");
    if (loginForm) {
        loginForm.addEventListener("submit", function (event) {
            const loginInput = document.getElementById("loginInput");
            if (!loginInput || loginInput.value.trim() === "") {
                event.preventDefault();
                showModal(
                    "error",
                    "Ошибка",
                    "Поле логина не может быть пустым. Введите логин из списка пользователей или выберите гостевой вход."
                );
            }
        });
    }

    const addToCartForm = document.getElementById("addToCartForm");
    if (addToCartForm) {
        const sizeSelect = document.getElementById("sizeSelect");
        const qtyInput = document.getElementById("qtyInput");

        function syncMaxStock() {
            if (!sizeSelect || !qtyInput) {
                return 0;
            }
            const opt = sizeSelect.options[sizeSelect.selectedIndex];
            const maxStock = parseInt(opt ? opt.dataset.stock : "0", 10) || 0;
            qtyInput.max = String(maxStock);
            return maxStock;
        }

        syncMaxStock();
        if (sizeSelect) {
            sizeSelect.addEventListener("change", syncMaxStock);
        }

        if (qtyInput) {
            qtyInput.addEventListener("input", function () {
                const maxStock = syncMaxStock();
                const val = Number(qtyInput.value);
                if (qtyInput.value !== "" && (!Number.isInteger(val) || val < 1 || val > maxStock)) {
                    showModal(
                        "error",
                        "Ошибка",
                        "Допустимое количество для выбранного размера: целое число от 1 до " + maxStock + "."
                    );
                    if (!Number.isInteger(val) || val < 1) {
                        qtyInput.value = "1";
                    } else if (val > maxStock) {
                        qtyInput.value = String(maxStock);
                    }
                }
            });
        }

        addToCartForm.addEventListener("submit", function (event) {
            const maxStock = syncMaxStock();
            const val = Number(qtyInput ? qtyInput.value : "0");
            if (!Number.isInteger(val) || val < 1 || val > maxStock) {
                event.preventDefault();
                showModal(
                    "error",
                    "Ошибка",
                    "Исправьте количество: введите целое число от 1 до " + maxStock + "."
                );
            }
        });
    }

    document.querySelectorAll(".qty-update-form").forEach(function (form) {
        form.addEventListener("submit", function (event) {
            const input = form.querySelector('input[name="quantity"]');
            const maxStock = parseInt(input ? input.dataset.max : "0", 10) || 0;
            const val = Number(input ? input.value : "0");
            if (!Number.isInteger(val) || val < 1 || val > maxStock) {
                event.preventDefault();
                showModal(
                    "error",
                    "Ошибка",
                    "Количество должно быть целым числом от 1 до " + maxStock + "."
                );
            }
        });
    });

    const editOrderDateForm = document.getElementById("editOrderDateForm");
    if (editOrderDateForm) {
        editOrderDateForm.addEventListener("submit", function (event) {
            const input = document.getElementById("editOrderDate");
            if (!input || input.value.trim() === "") {
                event.preventDefault();
                showModal("error", "Ошибка", "Выберите дату заказа перед сохранением.");
            }
        });
    }

    document.querySelectorAll(".js-confirm-form").forEach(function (form) {
        form.addEventListener("submit", function (event) {
            event.preventDefault();
            const msg = form.dataset.confirm || "Подтвердить выполнение необратимой операции?";
            showModal("warning", "Предупреждение", msg, function () {
                form.submit();
            });
        });
    });
})();
