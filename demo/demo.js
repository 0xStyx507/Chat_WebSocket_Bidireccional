const select = (id) => document.getElementById(id);
const state = select("ana-state");
const toggle = select("toggle");
const anaSend = select("ana-send");
const views = {};
const initial = { author: "Bruno", body: "Hola, Ana. Probemos qué pasa cuando se corta la conexión." };
let history;
let connection;
let timer;
for (const name of ["Ana", "Bruno"]) {
  const id = name.toLowerCase();
  views[name] = { feed: select(id + "-feed"), input: select(id + "-message"), read: 0 };
  select(id + "-form").addEventListener("submit", (event) => {
    event.preventDefault();
    const body = views[name].input.value.trim();
    if (!body || (name === "Ana" && connection !== "online")) return;
    history.push({ author: name, body });
    views[name].input.value = "";
    refresh();
  });
}
function refresh() {
  for (const [name, view] of Object.entries(views)) {
    if (name === "Ana" && connection !== "online") continue;
    for (const message of history.slice(view.read)) {
      const item = document.createElement("li");
      const label = document.createElement("strong");
      label.textContent = message.author;
      item.append(label, document.createTextNode(message.body));
      item.classList.toggle("own", message.author === name);
      view.feed.append(item);
    }
    view.read = history.length;
    view.feed.scrollTop = view.feed.scrollHeight;
  }
  state.textContent = { online: "Conectada", offline: "Sin conexión", recovering: "Reconectando…" }[connection];
  state.dataset.health = connection;
  toggle.textContent = connection === "online" ? "Simular corte de Ana" : "Restablecer conexión";
  toggle.disabled = connection === "recovering";
  anaSend.disabled = connection !== "online";
}
toggle.addEventListener("click", () => {
  if (connection === "online") {
    connection = "offline";
  } else if (connection === "offline") {
    connection = "recovering";
    timer = setTimeout(() => { connection = "online"; refresh(); }, 650);
  }
  refresh();
});
function reset() {
  clearTimeout(timer);
  history = [initial];
  connection = "online";
  for (const view of Object.values(views)) {
    view.read = 0;
    view.feed.replaceChildren();
    view.input.value = "";
  }
  refresh();
}
select("reset").addEventListener("click", reset);
reset();
