// A camera form sends itself when the photo arrives. A form with data-auto covers the page while it waits. No form is sent twice.
document.addEventListener("change", (event) => {
  const form = event.target.closest("form[data-auto]");
  if (form && event.target.files?.length) form.requestSubmit();
});

document.addEventListener("submit", (event) => {
  const form = event.target;
  if (form.dataset.sent || (saving && !form.matches("[data-auto]"))) { // the answer to one save at a time. A photo is never turned away
    event.preventDefault();
    return;
  }
  form.dataset.sent = "1";
  sessionStorage.setItem("endret", Date.now());
  if (!form.matches("[data-auto]")) {
    // A page that refreshes itself would forget the answer, and an iPhone before iOS 16 cannot do this. There the browser sends it.
    if (form !== refused && form.requestSubmit && !document.querySelector("meta[http-equiv=refresh]")) {
      event.preventDefault();
      save(form, event.submitter);
    }
    refused = undefined;
    return;
  }
  const photo = form.elements.photo?.files[0];
  if (photo) {
    event.preventDefault();
    remember(form);
    send(form, photo);
  }
  // Disabled only after the browser has collected the file.
  setTimeout(() => {
    document.querySelectorAll("input[type=file]").forEach((input) => (input.disabled = true));
    document.querySelector(".busy p").textContent = form.dataset.auto;
    document.querySelector(".busy").hidden = false;
    document.querySelector(".busy button").focus();
  });
});

// A form is sent from here, so that "back" leads to the page before and not to the same page once more: a page that comes again
// takes the place of the old one, and a page for editing leads back to the one it was opened from. A form that is refused saved
// nothing. The browser sends it again and shows the answer.
let saving, refused;
async function save(form, button) {
  saving = form;
  waiting(button);
  const body = new URLSearchParams(new FormData(form));
  if (button?.name) body.append(button.name, button.value);
  const answer = await fetch(form.action, { method: "POST", body, headers: { "X-Save": "1" }, redirect: "manual", keepalive: true }).catch(() => {});
  if (saving !== form) return; // on the way to another page
  saving = undefined;
  if (!answer || answer.status >= 500) {
    ready();
    alert("Fikk ikke svar. Det kan være lagret likevel, så se etter før du prøver igjen.");
    return;
  }
  if (answer.type === "opaqueredirect") { // the login has run out. The page leads there and back again, and gets its text back
    remember(form, true);
    location.reload();
    return;
  }
  if (answer.status !== 204) {
    ready();
    refused = form;
    form.requestSubmit(button);
    return;
  }
  const to = new URL(answer.headers.get("X-Next"), location.href);
  const before = window.navigation?.entries()[navigation.currentEntry.index - 1]?.url;
  const behind = before && new URL(before);
  if (to.pathname !== location.pathname) {
    if (behind && behind.pathname === to.pathname && (!to.search || to.search === behind.search)) history.back();
    else if (/^\/(bottle|back|sted|photo)\//.test(location.pathname)) location.replace(to); // a page for editing is done with
    else location.assign(to);
  } else if (to.hash) {
    history.replaceState(null, "", to); // to replace the page with a place on it would only scroll
    location.reload();
  } else location.replace(to);
}

// What was tapped looks pressed at once. The line comes only when the answer takes long enough to wonder, so that it does not flicker.
let timers = [];
function waiting(tapped) {
  tapped?.classList.add("pressed");
  if (timers.length) return;
  const line = document.querySelector(".wait");
  timers = [
    setTimeout(() => (line.hidden = !document.querySelector(".busy").hidden), 500),
    setTimeout(() => (line.firstElementChild.textContent = "Treg forbindelse, venter fortsatt"), 10000),
  ];
}
function waited() {
  timers.forEach(clearTimeout);
  timers = [];
  document.querySelectorAll(".pressed").forEach((e) => e.classList.remove("pressed"));
  document.querySelector(".wait").hidden = true;
  document.querySelector(".wait p").textContent = "";
}
// Links and everything else that leads to another page. A browser without this shows the line for forms only.
window.navigation?.addEventListener("navigate", (event) => {
  if (event.destination.sameDocument || event.downloadRequest !== null) return;
  saving = undefined;
  event.signal.addEventListener("abort", () => {
    waited();
    if (document.querySelector("meta[http-equiv=refresh]")) return; // it was the refresh that gave way to a form
    for (const form of document.forms) if (!form.matches("[data-auto]")) delete form.dataset.sent;
  });
  waiting(event.sourceElement);
});

// A photo is made smaller before it is sent, so that a poor connection carries a tenth of it. The server still makes its own from
// what it gets, whatever that is. Without this, or with a browser that cannot do it, the file goes as it is.
async function send(form, photo) {
  const parts = await smaller(photo, "taken" in form.dataset).catch(() => ({ photo }));
  if (!form.dataset.sent) return; // "Avbryt" in the meantime
  const fill = ({ formData }) => {
    formData.delete("photo");
    for (const [name, value] of Object.entries(parts)) formData.append(name, value);
  };
  form.addEventListener("formdata", fill, { once: true });
  form.submit();
}

// The hash of the file it came from is how the server knows a photo that was sent before. The first bytes say when it was taken.
// They can also say where, so they go along only for a wine from somewhere else. The server never stores them.
async function smaller(photo, taken) {
  const image = await createImageBitmap(photo, { imageOrientation: "from-image" }); // a Safari that would leave it lying refuses this
  const scale = 1400 / Math.max(image.width, image.height);
  if (scale >= 1) return { photo };
  const canvas = new OffscreenCanvas(Math.round(image.width * scale), Math.round(image.height * scale));
  const paper = canvas.getContext("2d");
  paper.fillStyle = "white"; // behind a transparent picture
  paper.fillRect(0, 0, canvas.width, canvas.height);
  paper.imageSmoothingQuality = "high";
  paper.drawImage(image, 0, 0, canvas.width, canvas.height);
  image.close();
  const [small, hash] = await Promise.all([
    canvas.convertToBlob({ type: "image/jpeg", quality: 0.92 }),
    photo.arrayBuffer().then((bytes) => crypto.subtle.digest("SHA-256", bytes)),
  ]);
  const original = [...new Uint8Array(hash)].map((byte) => byte.toString(16).padStart(2, "0")).join("");
  return { original, ...(taken && { head: photo.slice(0, 70000) }), photo: small };
}

// A form that is refused gets back what was typed. The browser forgets it, because the fields ask it not to suggest old words.
// Kept in this tab only, until the next page that is not the error page.
const typed = (form) => [...form.elements].filter((e) => e.name && !["hidden", "file", "submit", "button"].includes(e.type));
function remember(form, refused) {
  const fields = typed(form).map((e) => [e.name, e.value, e.checked]);
  sessionStorage.setItem("skjema", JSON.stringify({ page: location.href, form: [...document.forms].indexOf(form), fields, refused }));
}
document.addEventListener("submit", (event) => {
  if (!event.defaultPrevented) remember(event.target);
});
function recall() {
  const kept = JSON.parse(sessionStorage.getItem("skjema") ?? "null");
  if (!kept) return;
  const back = document.querySelector("#refused");
  if (back) {
    back.hidden = false;
    back.onclick = () => history.back();
    sessionStorage.setItem("skjema", JSON.stringify({ ...kept, refused: true }));
    return;
  }
  sessionStorage.removeItem("skjema");
  const form = document.forms[kept.form];
  if (!kept.refused || kept.page !== location.href || !form) return;
  typed(form).forEach((field, i) => {
    const [name, value, checked] = kept.fields[i] ?? [];
    if (field.name !== name || (field.value === value && field.checked === checked)) return;
    if (field.type === "radio" || field.type === "checkbox") field.checked = checked;
    else field.value = value;
    for (let box = field.closest("details"); box; box = box.parentElement.closest("details")) box.open = true;
  });
}

// The number of shelves in a place, one up or down.
document.addEventListener("click", (event) => {
  const button = event.target.closest("[data-step]");
  if (!button) return;
  const input = button.parentElement.querySelector("input");
  if (button.dataset.step > 0) input.stepUp();
  else input.stepDown();
});

// "Avbryt" and Escape stop the request. Without this, a request that the browser gave up left the page covered for good.
// A photo may have arrived already, and Skapet shows what waits. The text of a question stays, to be corrected.
function cancel() {
  const sent = document.querySelector("form[data-sent][data-auto]");
  if (!sent) return;
  if (sent.enctype === "multipart/form-data") {
    delete sent.dataset.sent;
    location.assign("/");
    return;
  }
  window.stop();
  ready();
}
document.querySelector(".busy button").addEventListener("click", cancel);
addEventListener("keydown", (event) => {
  if (event.key === "Escape") cancel();
});

// ready makes the page usable again.
function ready() {
  waited();
  saving = undefined;
  for (const form of document.forms) delete form.dataset.sent;
  document.querySelectorAll("input[type=file]").forEach((input) => (input.disabled = false));
  document.querySelector(".busy").hidden = true;
}

// The back button can bring the page back as it was left. When something was saved since, it is old.
const shown = Date.now();
addEventListener("pageshow", (event) => {
  ready();
  if (event.persisted && Number(sessionStorage.getItem("endret")) > shown) {
    location.reload();
    return;
  }
  for (const form of document.forms) {
    if (form.matches("[data-auto]")) form.reset();
  }
  filter();
  recall();
});

// A type that was chosen far out on the line is still in sight.
document.querySelector(".swipe [aria-current]")?.scrollIntoView({ inline: "center", block: "nearest" });

// Search in the overview: every word must be somewhere in the wine. Accents do not matter.
const search = document.querySelector("#search");
const plain = (text) => text.normalize("NFD").replace(/\p{M}/gu, "").toLowerCase();
function filter() {
  if (!search) return;
  search.closest(".search").hidden = false;
  const words = plain(search.value).split(/[^\p{L}\p{N}]+/u).filter(Boolean);
  let shown = 0;
  for (const wine of document.querySelectorAll(".wines > li")) {
    const text = plain([...wine.querySelectorAll("small span, strong, .tag")].map((e) => e.textContent).join(" ")).split(/[^\p{L}\p{N}]+/u);
    // A short number is a shelf or a whole word: "hylle 4" is not Gran Reserva 904.
    wine.hidden = !words.every((word) => text.some((part) => (/^\d{1,2}$/.test(word) ? part === word : part.startsWith(word))));
    shown += !wine.hidden;
  }
  for (const group of document.querySelectorAll(".group")) {
    group.hidden = words.length > 0 && !group.querySelector(".wines > li:not([hidden])");
  }
  const dish = document.querySelector(".dish"); // the wines come right below the search
  if (dish) dish.hidden = words.length > 0;
  document.querySelector("#none").hidden = shown > 0 || !words.length;
}
search?.addEventListener("input", filter);

// A price saves itself when its field is left, so that a visit to another page loses nothing. The button saves what did not.
document.addEventListener("change", async (event) => {
  const field = event.target;
  const form = field.closest("form[data-each]");
  if (!form) return;
  const row = field.closest("li");
  const before = row.querySelector("input[type=hidden]");
  const said = row.querySelector(".saved");
  const value = field.value;
  said.textContent = field.checkValidity() ? "" : "Bare tall";
  if (said.textContent) return;
  sessionStorage.setItem("endret", Date.now());
  try {
    const body = new URLSearchParams({ [field.name]: value, [before.name]: before.value, stille: "1" });
    const answer = await fetch(form.action, { method: "POST", body, redirect: "manual", keepalive: true });
    if (answer.status !== 204) return;
    before.value = value;
    if (field.value === value) said.textContent = "Lagret";
  } catch {} // no connection: the button is still there
});

// How to get the app on the phone. Shown after the first bottle, and never again after "Ikke nå" or in the installed app.
// Android asks when we say so. On an iPhone, only the person can do it. "standalone" is there in its browsers and nowhere else.
const install = document.querySelector("#install");
const offer = (kind) => {
  if (!install || localStorage.getItem("ikke-installer")) return;
  install.querySelectorAll("." + kind).forEach((part) => (part.hidden = false));
  install.hidden = false;
};
if (navigator.standalone === false) offer("iphone");
addEventListener("beforeinstallprompt", (event) => {
  if (!install) return;
  event.preventDefault();
  offer("android");
  install.querySelector("button.android").onclick = () => {
    install.hidden = true;
    event.prompt();
  };
});
install?.querySelector(".later").addEventListener("click", () => {
  localStorage.setItem("ikke-installer", "1");
  install.hidden = true;
});

// The invitation goes to the share sheet of the phone, or to the clipboard where there is none.
document.addEventListener("click", async (event) => {
  const button = event.target.closest("[data-share]");
  if (!button) return;
  const text = document.getElementById(button.dataset.share).textContent;
  try {
    if (navigator.share) await navigator.share({ text });
    else {
      await navigator.clipboard.writeText(text);
      button.textContent = "Kopiert";
    }
  } catch {} // closed without sending
});
