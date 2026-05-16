import { invoke } from "@tauri-apps/api/core";
import "./styles.css";

const state = {
  games: [],
  selectedId: null,
  query: "",
  system: "all"
};

const app = document.querySelector("#app");

async function mgCore(args) {
  return invoke("mg_core", { args });
}

async function loadGames() {
  const output = await mgCore(["list", "--json"]);
  state.games = JSON.parse(output);
  state.selectedId = state.selectedId || state.games[0]?.id || null;
  render();
}

async function launchSelected() {
  if (!state.selectedId) return;
  await mgCore(["launch", "--id", state.selectedId]);
}

function systems() {
  return ["all", ...Array.from(new Set(state.games.map((game) => game.system))).sort()];
}

function filteredGames() {
  const query = state.query.trim().toLowerCase();
  return state.games.filter((game) => {
    const matchesSystem = state.system === "all" || game.system === state.system;
    const haystack = `${game.title} ${game.id} ${game.system}`.toLowerCase();
    return matchesSystem && (!query || haystack.includes(query));
  });
}

function selectedGame() {
  return state.games.find((game) => game.id === state.selectedId) || filteredGames()[0] || null;
}

function render() {
  const games = filteredGames();
  const selected = selectedGame();
  app.innerHTML = `
    <header class="header">
      <div class="brand-mark">MG</div>
      <div>
        <h1>MONKEEGAMES</h1>
        <p>LOCAL RETRO GAME CENTER</p>
      </div>
      <button class="primary" id="reload">Reload</button>
    </header>
    <main class="shell">
      <aside class="sidebar">
        <input id="search" value="${escapeHTML(state.query)}" placeholder="Search games" />
        <div class="segments">
          ${systems().map((system) => `<button class="${state.system === system ? "active" : ""}" data-system="${system}">${system.toUpperCase()}</button>`).join("")}
        </div>
        <div class="list">
          ${games.map((game) => `
            <button class="game ${selected?.id === game.id ? "selected" : ""}" data-id="${game.id}">
              <span>${escapeHTML(game.title)}</span>
              <small>${escapeHTML(game.system.toUpperCase())}</small>
            </button>
          `).join("")}
        </div>
      </aside>
      <section class="detail">
        ${selected ? gameDetail(selected) : `<h2>NO GAMES FOUND</h2>`}
      </section>
    </main>
  `;
  bindEvents();
}

function gameDetail(game) {
  return `
    <h2>${escapeHTML(game.title)}</h2>
    <div class="info">
      ${game.producer ? infoRow("PRODUCER", game.producer) : ""}
      ${game.year ? infoRow("YEAR", game.year) : ""}
      ${infoRow("ID", game.id)}
      ${infoRow("SYSTEM", game.system)}
      ${infoRow("ROM", game.rom)}
      ${infoRow("CORE", game.core)}
    </div>
    <div class="actions">
      <button class="primary" id="launch">Launch</button>
    </div>
  `;
}

function infoRow(label, value) {
  return `<div class="info-row"><strong>${label}</strong><span>${escapeHTML(value || "")}</span></div>`;
}

function bindEvents() {
  document.querySelector("#reload")?.addEventListener("click", loadGames);
  document.querySelector("#launch")?.addEventListener("click", launchSelected);
  document.querySelector("#search")?.addEventListener("input", (event) => {
    state.query = event.target.value;
    render();
  });
  document.querySelectorAll("[data-system]").forEach((button) => {
    button.addEventListener("click", () => {
      state.system = button.dataset.system;
      render();
    });
  });
  document.querySelectorAll("[data-id]").forEach((button) => {
    button.addEventListener("click", () => {
      state.selectedId = button.dataset.id;
      render();
    });
  });
}

function escapeHTML(value) {
  return String(value)
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;")
    .replaceAll("'", "&#039;");
}

loadGames().catch((error) => {
  app.innerHTML = `<main class="error"><h1>MONKEEGAMES</h1><p>${escapeHTML(error)}</p></main>`;
});
