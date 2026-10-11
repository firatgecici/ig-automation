(function () {
  "use strict";

  var themeToggle = document.getElementById("theme-toggle");
  if (themeToggle) {
    function syncIcon() {
      var isDark = document.documentElement.getAttribute("data-theme") === "dark";
      themeToggle.textContent = isDark ? "☀️" : "🌙";
    }
    syncIcon();
    themeToggle.addEventListener("click", function () {
      var isDark = document.documentElement.getAttribute("data-theme") === "dark";
      if (isDark) {
        document.documentElement.removeAttribute("data-theme");
        localStorage.setItem("theme", "light");
      } else {
        document.documentElement.setAttribute("data-theme", "dark");
        localStorage.setItem("theme", "dark");
      }
      syncIcon();
    });
  }

  var dmMessageInput = document.getElementById("dm-message-input");
  var dmMessageCounter = document.getElementById("dm-message-counter");
  if (dmMessageInput && dmMessageCounter) {
    var dmMessageMax = parseInt(dmMessageInput.getAttribute("maxlength"), 10) || 1000;
    function updateDMCounter() {
      // Count Unicode characters, not UTF-16 code units, so an emoji still
      // counts as one — matches how the backend counts (len([]rune(...))).
      var length = Array.from(dmMessageInput.value).length;
      dmMessageCounter.textContent = length + "/" + dmMessageMax;
      dmMessageCounter.classList.toggle("counter-warning", length > dmMessageMax * 0.9);
    }
    updateDMCounter();
    dmMessageInput.addEventListener("input", updateDMCounter);
  }

  document.querySelectorAll("form[data-confirm]").forEach(function (form) {
    form.addEventListener("submit", function (e) {
      if (!window.confirm(form.dataset.confirm)) {
        e.preventDefault();
      }
    });
  });

  document.querySelectorAll(".card-menu-btn").forEach(function (btn) {
    var dropdown = btn.nextElementSibling;
    btn.addEventListener("click", function (e) {
      e.stopPropagation();
      var wasHidden = dropdown.hidden;
      document.querySelectorAll(".card-menu-dropdown").forEach(function (d) {
        d.hidden = true;
      });
      dropdown.hidden = !wasHidden;
    });
  });

  document.addEventListener("click", function () {
    document.querySelectorAll(".card-menu-dropdown").forEach(function (d) {
      d.hidden = true;
    });
  });

  var variantList = document.getElementById("variant-list");
  var addVariantBtn = document.getElementById("add-variant");
  var MAX_VARIANTS = 3;

  function makeVariantRow(value) {
    var row = document.createElement("div");
    row.className = "variant-row";

    var input = document.createElement("input");
    input.type = "text";
    input.name = "reply_variant";
    input.required = true;
    input.value = value || "";

    var removeBtn = document.createElement("button");
    removeBtn.type = "button";
    removeBtn.className = "btn btn-outline btn-small remove-variant";
    removeBtn.textContent = "Kaldır";

    row.appendChild(input);
    row.appendChild(removeBtn);
    return row;
  }

  function updateAddVariantVisibility() {
    if (!variantList || !addVariantBtn) return;
    addVariantBtn.hidden = variantList.children.length >= MAX_VARIANTS;
  }

  if (variantList) {
    variantList.addEventListener("click", function (e) {
      if (e.target.classList.contains("remove-variant")) {
        if (variantList.children.length > 1) {
          e.target.closest(".variant-row").remove();
          updateAddVariantVisibility();
        }
      }
    });
  }

  if (addVariantBtn) {
    addVariantBtn.addEventListener("click", function () {
      if (variantList.children.length < MAX_VARIANTS) {
        variantList.appendChild(makeVariantRow(""));
        updateAddVariantVisibility();
      }
    });
    updateAddVariantVisibility();
  }

  document.querySelectorAll(".chip-suggestion").forEach(function (btn) {
    btn.addEventListener("click", function () {
      var text = btn.dataset.suggestion;
      if (!variantList) return;

      var inputs = variantList.querySelectorAll('input[name="reply_variant"]');
      for (var i = 0; i < inputs.length; i++) {
        if (!inputs[i].value.trim()) {
          inputs[i].value = text;
          return;
        }
      }
      if (variantList.children.length < MAX_VARIANTS) {
        variantList.appendChild(makeVariantRow(text));
        updateAddVariantVisibility();
      }
    });
  });

  var mediaPicker = document.getElementById("media-picker");
  var mediaIdInput = document.getElementById("media-id-input");
  var loadMoreBtn = document.getElementById("load-more-media");

  if (mediaPicker && mediaIdInput) {
    var nextCursor = "";

    function renderMediaItems(items, append) {
      if (!append) {
        mediaPicker.innerHTML = "";
      }
      if (items.length === 0 && !append) {
        mediaPicker.innerHTML = '<p class="hint">Gösterilecek post bulunamadı.</p>';
        return;
      }
      items.forEach(function (item) {
        var el = document.createElement("div");
        el.className = "media-item";
        el.dataset.id = item.id;
        if (item.id === mediaIdInput.value) {
          el.classList.add("selected");
        }

        var thumb = item.thumbnail_url || item.media_url;
        if (thumb) {
          var img = document.createElement("img");
          img.src = thumb;
          img.alt = item.caption || item.id;
          el.appendChild(img);
        }

        var caption = document.createElement("div");
        caption.className = "media-caption";
        caption.textContent = (item.caption || item.id).slice(0, 60);
        el.appendChild(caption);

        el.addEventListener("click", function () {
          mediaPicker.querySelectorAll(".media-item.selected").forEach(function (sel) {
            sel.classList.remove("selected");
          });
          el.classList.add("selected");
          mediaIdInput.value = item.id;
        });

        mediaPicker.appendChild(el);
      });
    }

    function loadMedia(after, append) {
      var url = "/api/media" + (after ? "?after=" + encodeURIComponent(after) : "");
      fetch(url)
        .then(function (res) {
          if (!res.ok) throw new Error("failed to load media");
          return res.json();
        })
        .then(function (body) {
          var data = body.data || {};
          renderMediaItems(data.items || [], append);
          nextCursor = data.next_cursor || "";
          if (loadMoreBtn) {
            loadMoreBtn.hidden = !nextCursor;
          }
        })
        .catch(function () {
          if (!append) {
            mediaPicker.innerHTML = '<p class="hint">Postlar yüklenemedi. Instagram API bağlantısını kontrol et.</p>';
          }
        });
    }

    loadMedia("", false);

    if (loadMoreBtn) {
      loadMoreBtn.addEventListener("click", function () {
        loadMedia(nextCursor, true);
      });
    }
  }
})();
