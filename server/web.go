package main

import (
	"io"
	"net/http"
)

func (s *Server) handleWebApp(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data: https://*.basemaps.cartocdn.com https://tile.openstreetmap.org https://*.tile.opentopomap.org; style-src 'unsafe-inline'; script-src 'self' 'unsafe-inline'; frame-ancestors 'none'")
	w.WriteHeader(http.StatusOK)
	_, _ = io.WriteString(w, waymarkWebHTML)
}

const waymarkWebHTML = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Waymark — Private E2EE Location Timeline</title>
<style>
  :root {
    --bg: #000000;
    --panel: #0a0d13;
    --panel2: #111622;
    --border: #1e2636;
    --text: #f3f6fb;
    --muted: #8b95a7;
    --accent: #38bdf8;
    --accent-fg: #041d2e;
    --ok: #34d399;
    --warn: #fbbf24;
    --danger: #f87171;
  }
  * { box-sizing: border-box; }
  html, body { margin: 0; padding: 0; height: 100%; background: var(--bg); color: var(--text); font-family: system-ui, -apple-system, Segoe UI, Roboto, Inter, sans-serif; }
  button, .btn {
    display: inline-flex; align-items: center; justify-content: center; gap: 6px;
    padding: 8px 13px; border-radius: 9px; border: 1px solid transparent;
    font-size: 13px; font-weight: 600; cursor: pointer; text-decoration: none;
    background: var(--accent); color: var(--accent-fg); transition: filter 0.12s;
  }
  button:hover, .btn:hover { filter: brightness(1.08); }
  button:disabled { opacity: 0.5; cursor: not-allowed; }
  button.sec, .btn.sec { background: var(--panel2); color: var(--text); border-color: var(--border); }
  button.danger { background: rgba(248,113,113,0.14); color: var(--danger); border-color: rgba(248,113,113,0.35); }
  button.sm, .btn.sm { padding: 5px 10px; font-size: 12px; border-radius: 7px; }
  input, select, textarea {
    width: 100%; padding: 9px 11px; border-radius: 9px;
    border: 1px solid var(--border); background: var(--panel2);
    color: var(--text); font-size: 13px; outline: none; font-family: inherit;
  }
  input:focus, select:focus, textarea:focus { border-color: var(--accent); }
  label { display: block; font-size: 12px; color: var(--muted); margin-bottom: 4px; }
  .hidden { display: none !important; }
  .mono { font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace; font-weight: 700; }
  .sub { font-size: 12px; color: var(--muted); }
  .badge { display: inline-block; padding: 2px 8px; border-radius: 99px; font-size: 11px; font-weight: 600; }
  .b-ok { background: rgba(52,211,153,0.15); color: var(--ok); }
  .b-warn { background: rgba(251,191,36,0.15); color: var(--warn); }
  .b-acc { background: rgba(56,189,248,0.16); color: var(--accent); }
  .toast {
    position: fixed; top: 14px; right: 14px; z-index: 999;
    padding: 10px 14px; border-radius: 10px; font-size: 13px; max-width: 380px;
    box-shadow: 0 8px 24px rgba(0,0,0,0.6); display: none;
  }
  .toast.ok { display: block; background: #052e1e; color: var(--ok); border: 1px solid rgba(52,211,153,0.4); }
  .toast.err { display: block; background: #3b0f14; color: var(--danger); border: 1px solid rgba(248,113,113,0.4); }

  /* Auth / Setup / Vault cards */
  .center-shell { min-height: 100%; display: flex; align-items: center; justify-content: center; padding: 24px 16px; }
  .auth-card { width: 100%; max-width: 470px; background: var(--panel); border: 1px solid var(--border); border-radius: 18px; padding: 26px; }
  .brand { display: flex; align-items: center; gap: 11px; }
  .logo {
    width: 36px; height: 36px; border-radius: 10px;
    background: linear-gradient(135deg, #38bdf8, #0284c7);
    color: #031926; display: grid; place-items: center; font-weight: 900; font-size: 18px;
  }
  .field { margin-bottom: 12px; }
  .code-hero {
    display: flex; align-items: center; justify-content: space-between; gap: 10px; flex-wrap: wrap;
    background: #06101c; border: 1px dashed var(--accent); border-radius: 10px; padding: 11px 13px; margin: 10px 0 14px;
  }

  /* Main App Shell */
  .app-shell { display: flex; flex-direction: column; height: 100%; }
  .topbar {
    display: flex; align-items: center; justify-content: space-between; gap: 12px; flex-wrap: wrap;
    padding: 10px 16px; background: var(--panel); border-bottom: 1px solid var(--border); flex-shrink: 0;
  }
  .nav-tabs { display: flex; gap: 4px; flex-wrap: wrap; }
  .nav-tab {
    background: transparent; color: var(--muted); border: 1px solid transparent; padding: 7px 12px; border-radius: 8px; font-size: 13px; font-weight: 600; cursor: pointer;
  }
  .nav-tab.active { background: rgba(56,189,248,0.14); color: var(--accent); border-color: rgba(56,189,248,0.3); }
  .nav-tab:hover:not(.active) { color: var(--text); background: var(--panel2); }
  .app-body { flex: 1; overflow: hidden; display: flex; min-height: 0; }

  /* Map tab */
  .map-layout { display: flex; flex: 1; min-width: 0; min-height: 0; }
  .sidebar {
    width: 340px; max-width: 100%; background: var(--panel); border-right: 1px solid var(--border);
    display: flex; flex-direction: column; overflow: hidden; flex-shrink: 0;
  }
  .sidebar-head { padding: 12px; border-bottom: 1px solid var(--border); }
  .sidebar-scroll { flex: 1; overflow-y: auto; padding: 12px; }
  .map-stage { flex: 1; position: relative; background: #05070b; overflow: hidden; min-width: 0; }
  canvas#mapCanvas { width: 100%; height: 100%; display: block; cursor: grab; touch-action: none; }
  canvas#mapCanvas:active { cursor: grabbing; }
  .map-controls {
    position: absolute; top: 12px; right: 12px; display: flex; flex-direction: column; gap: 6px; z-index: 10;
  }
  .map-overlay-bar {
    position: absolute; bottom: 12px; left: 12px; right: 12px; z-index: 10;
    display: flex; align-items: center; gap: 10px; flex-wrap: wrap;
    background: rgba(10,13,19,0.92); border: 1px solid var(--border); border-radius: 12px; padding: 8px 12px;
    backdrop-filter: blur(8px);
  }
  .map-attrib {
    position: absolute; top: 12px; left: 12px; z-index: 10;
    background: rgba(0,0,0,0.68); color: var(--muted); font-size: 11px; padding: 3px 8px; border-radius: 6px;
  }
  .seg-card {
    background: var(--panel2); border: 1px solid var(--border); border-radius: 10px;
    padding: 9px 11px; margin-bottom: 8px; cursor: pointer;
  }
  .seg-card:hover { border-color: var(--accent); }
  .seg-visit { border-left: 3px solid var(--accent); }
  .seg-move { border-left: 3px solid var(--ok); }
  .mini-stats { display: grid; grid-template-columns: repeat(3, 1fr); gap: 6px; margin-top: 8px; }
  .mini-stat { background: var(--panel2); border: 1px solid var(--border); border-radius: 8px; padding: 6px 8px; }
  .mini-stat .k { font-size: 10px; color: var(--muted); }
  .mini-stat .v { font-size: 13px; font-weight: 700; }

  /* Page tabs */
  .page-scroll { flex: 1; overflow-y: auto; padding: 22px 18px 60px; }
  .page-wrap { max-width: 1040px; margin: 0 auto; }
  .card { background: var(--panel); border: 1px solid var(--border); border-radius: 15px; padding: 18px; margin-bottom: 16px; }
  .card h2 { margin: 0 0 12px; font-size: 16px; }
  .grid-stats { display: grid; grid-template-columns: repeat(auto-fit, minmax(155px, 1fr)); gap: 12px; margin-bottom: 16px; }
  .stat { background: var(--panel); border: 1px solid var(--border); border-radius: 13px; padding: 14px 16px; }
  .stat .k { font-size: 12px; color: var(--muted); }
  .stat .v { font-size: 22px; font-weight: 800; margin-top: 2px; }
  .row { display: flex; gap: 10px; flex-wrap: wrap; align-items: flex-end; }
  .row > * { flex: 1 1 140px; }
  table { width: 100%; border-collapse: collapse; font-size: 13px; }
  th, td { text-align: left; padding: 9px 8px; border-bottom: 1px solid var(--border); }
  th { font-size: 11px; color: var(--muted); font-weight: 600; }
  .table-wrap { overflow-x: auto; }
  .bar-track { height: 10px; border-radius: 99px; background: var(--panel2); overflow: hidden; margin-top: 4px; }
  .bar-fill { height: 100%; border-radius: 99px; }
  .chart-bars { display: grid; grid-template-columns: repeat(12, 1fr); gap: 6px; align-items: end; height: 150px; padding-top: 16px; }
  .chart-col { display: flex; flex-direction: column; align-items: center; justify-content: flex-end; height: 100%; gap: 4px; }
  .chart-bar { width: 100%; min-height: 2px; border-radius: 6px 6px 2px 2px; background: linear-gradient(180deg, #38bdf8, #0284c7); }
  .chart-lbl { font-size: 10px; color: var(--muted); }
  .chart-val { font-size: 9px; color: var(--text); }
  .legend { display: flex; gap: 12px; flex-wrap: wrap; font-size: 11px; color: var(--muted); }
  .dot { display: inline-block; width: 9px; height: 9px; border-radius: 50%; margin-right: 4px; vertical-align: middle; }
  @media (max-width: 820px) {
    .map-layout { flex-direction: column-reverse; }
    .sidebar { width: 100%; height: 42%; border-right: 0; border-top: 1px solid var(--border); }
    .map-stage { height: 58%; }
  }
</style>
</head>
<body>
<div id="toast" class="toast"></div>

<!-- 1. FIRST-RUN SETUP -->
<div id="setupView" class="center-shell hidden">
  <div class="auth-card">
    <div class="brand" style="margin-bottom:14px;">
      <div class="logo">W</div>
      <div>
        <div style="font-size:19px; font-weight:800;">Waymark Setup</div>
        <div class="sub">Zero-Knowledge Personal Location Timeline</div>
      </div>
    </div>
    <p class="sub" style="margin-top:0;">No users exist yet. Register with the bootstrap invite code in the Android app, or create your admin account here:</p>
    <div id="bootCodeWrap" class="hidden">
      <label>Option A — Bootstrap Invite Code (1 use, Admin):</label>
      <div class="code-hero">
        <span id="bootCode" class="mono" style="font-size:17px; color:var(--accent);"></span>
        <button class="sm" type="button" onclick="copyText(document.getElementById('bootCode').textContent, 'Invite code copied!')">Copy Code</button>
      </div>
    </div>
    <hr style="border:0; border-top:1px solid var(--border); margin:14px 0;">
    <form onsubmit="doSetup(event)">
      <div class="field"><label>Admin Username</label><input id="setupUser" required minlength="3" maxlength="32" placeholder="e.g. admin" autocomplete="username"></div>
      <div class="field"><label>Display Name</label><input id="setupDisplay" maxlength="64" placeholder="e.g. Alex"></div>
      <div class="field"><label>Password (min. 8 characters)</label><input id="setupPass" type="password" required minlength="8" autocomplete="new-password"></div>
      <button type="submit" style="width:100%;">Create Admin Account</button>
    </form>
  </div>
</div>

<!-- 2. LOGIN / REGISTER -->
<div id="loginView" class="center-shell hidden">
  <div class="auth-card">
    <div class="brand" style="margin-bottom:16px;">
      <div class="logo">W</div>
      <div>
        <div style="font-size:19px; font-weight:800;">Waymark</div>
        <div class="sub">Zero-Knowledge E2EE Timeline</div>
      </div>
    </div>
    <div style="display:flex; gap:8px; margin-bottom:14px;">
      <button id="tabBtnSignIn" class="sm" type="button" onclick="toggleAuthMode(false)">Sign In</button>
      <button id="tabBtnReg" class="sec sm" type="button" onclick="toggleAuthMode(true)">Register (Invite)</button>
    </div>
    <form onsubmit="doAuth(event)">
      <div class="field"><label>Username</label><input id="authUser" required autocomplete="username"></div>
      <div id="authDisplayWrap" class="field hidden"><label>Display Name</label><input id="authDisplay" maxlength="64"></div>
      <div class="field"><label>Password</label><input id="authPass" type="password" required autocomplete="current-password"></div>
      <div id="authInviteWrap" class="field hidden"><label>Invite Code</label><input id="authInvite" placeholder="WMK-XXXX-XXXX"></div>
      <button id="authSubmitBtn" type="submit" style="width:100%;">Sign In</button>
    </form>
  </div>
</div>

<!-- 3. VAULT UNLOCK / INITIALIZE -->
<div id="vaultView" class="center-shell hidden">
  <div class="auth-card">
    <div class="brand" style="margin-bottom:12px;">
      <div class="logo">W</div>
      <div>
        <div id="vaultTitle" style="font-size:18px; font-weight:800;">Unlock E2EE Vault</div>
        <div class="sub">Decryption happens 100% locally in your browser</div>
      </div>
    </div>
    <p id="vaultDesc" class="sub" style="margin-top:0;">Enter your Vault Passphrase to decrypt your coordinates, places, and trips. Your passphrase never leaves this device.</p>
    <div id="webCryptoWarn" class="hidden" style="background:rgba(251,191,36,0.12); border:1px solid rgba(251,191,36,0.35); color:var(--warn); border-radius:10px; padding:10px 12px; font-size:12px; margin-bottom:12px;">
      <strong>HTTPS required for Vault decryption:</strong> Browsers disable WebCrypto (<code>crypto.subtle</code>) over plain LAN HTTP. Open Waymark via your HTTPS reverse proxy domain (or <code>localhost</code>) to unlock your E2EE map. Admin tools still work over LAN HTTP below.
    </div>
    <form onsubmit="doVaultSubmit(event)">
      <div class="field"><label>Vault Passphrase (min. 8 chars)</label><input id="vaultPass" type="password" required minlength="8" autocomplete="off"></div>
      <div id="vaultConfirmWrap" class="field hidden"><label>Confirm Vault Passphrase</label><input id="vaultPass2" type="password" minlength="8" autocomplete="off"></div>
      <button id="vaultBtn" type="submit" style="width:100%;">Unlock Vault</button>
    </form>
    <div style="display:flex; justify-content:space-between; margin-top:12px; gap:8px; flex-wrap:wrap;">
      <button id="skipToAdminBtn" class="sec sm hidden" type="button" onclick="openWithoutVault('admin')">Open Admin Only</button>
      <button class="sec sm" type="button" onclick="doLogout()">Sign Out</button>
    </div>
  </div>
</div>

<!-- 4. MAIN APP -->
<div id="appShell" class="app-shell hidden">
  <header class="topbar">
    <div class="brand">
      <div class="logo" style="width:30px; height:30px; font-size:15px;">W</div>
      <strong style="font-size:16px;">Waymark</strong>
      <span id="vaultBadge" class="badge b-ok">E2EE Unlocked</span>
    </div>
    <nav class="nav-tabs">
      <button class="nav-tab active" data-tab="map" onclick="switchTab('map')">Map &amp; Timeline</button>
      <button class="nav-tab" data-tab="wrapped" onclick="switchTab('wrapped')">Wrapped</button>
      <button class="nav-tab" data-tab="places" onclick="switchTab('places')">Places</button>
      <button class="nav-tab" data-tab="trips" onclick="switchTab('trips')">Trips</button>
      <button class="nav-tab" data-tab="io" onclick="switchTab('io')">Import / Export</button>
      <button id="adminTabBtn" class="nav-tab hidden" data-tab="admin" onclick="switchTab('admin')">Admin</button>
    </nav>
    <div style="display:flex; gap:6px; align-items:center;">
      <span id="userLabel" class="sub"></span>
      <button class="sec sm" onclick="lockVault()">Lock</button>
      <button class="danger sm" onclick="doLogout()">Sign Out</button>
    </div>
  </header>

  <div class="app-body">
    <!-- MAP & TIMELINE -->
    <section id="tab-map" class="map-layout">
      <aside class="sidebar">
        <div class="sidebar-head">
          <div class="row" style="gap:6px; margin-bottom:6px;">
            <div>
              <label>Range</label>
              <select id="rangeMode" onchange="loadTimelineRange()">
                <option value="day" selected>Single Day</option>
                <option value="7d">Last 7 Days</option>
                <option value="month">This Month</option>
                <option value="year">This Year</option>
                <option value="all">All Time</option>
              </select>
            </div>
            <div id="dayPickWrap">
              <label>Day</label>
              <input id="dayInput" type="date" onchange="loadTimelineRange()">
            </div>
          </div>
          <div style="display:flex; gap:6px; align-items:center; margin-bottom:6px;">
            <select id="recordedDaysSel" onchange="pickRecordedDay()" style="flex:1;">
              <option value="">Jump to recorded day…</option>
            </select>
            <button class="sec sm" onclick="loadTimelineRange()">↻</button>
            <button id="delDayBtn" class="danger sm" title="Delete selected day" onclick="deleteSelectedDay()">🗑</button>
          </div>
          <div class="mini-stats">
            <div class="mini-stat"><div class="k">Distance</div><div id="stDayDist" class="v">0 km</div></div>
            <div class="mini-stat"><div class="k">Stops</div><div id="stDayStops" class="v">0</div></div>
            <div class="mini-stat"><div class="k">Points</div><div id="stDayPts" class="v">0</div></div>
          </div>
        </div>
        <div class="sidebar-scroll">
          <div class="legend" style="margin-bottom:8px;">
            <span><i class="dot" style="background:#34d399;"></i>Walk</span>
            <span><i class="dot" style="background:#fbbf24;"></i>Bike</span>
            <span><i class="dot" style="background:#38bdf8;"></i>Drive</span>
            <span><i class="dot" style="background:#a78bfa;"></i>Visit</span>
          </div>
          <div id="timelineList"><p class="sub">No location points loaded yet.</p></div>
        </div>
      </aside>
      <div class="map-stage">
        <canvas id="mapCanvas"></canvas>
        <div id="mapAttrib" class="map-attrib">© OpenStreetMap contributors © CARTO</div>
        <div class="map-controls">
          <select id="tileStyle" onchange="changeTileStyle()" style="width:132px; background:rgba(10,13,19,0.92);">
            <option value="carto_dark" selected>Carto Dark</option>
            <option value="osm">OpenStreetMap</option>
            <option value="opentopo">OpenTopoMap</option>
            <option value="grid">Offline Grid</option>
          </select>
          <button class="sec sm" onclick="zoomBy(1)">+</button>
          <button class="sec sm" onclick="zoomBy(-1)">−</button>
          <button class="sec sm" onclick="fitPointsBounds()">Fit</button>
          <button id="heatToggleBtn" class="sec sm" onclick="toggleHeatmap()">Heat: Off</button>
          <button id="pickPlaceBtn" class="sec sm" onclick="toggleMapPickPlace()">+ Place</button>
        </div>
        <div id="playbackBar" class="map-overlay-bar hidden">
          <button id="playBtn" class="sm" onclick="togglePlayback()">▶ Play</button>
          <input id="playSlider" type="range" min="0" max="0" value="0" oninput="onScrub()" style="flex:1; padding:0;">
          <span id="playTime" class="mono" style="font-size:12px; min-width:56px;">--:--</span>
        </div>
      </div>
    </section>

    <!-- TRAVEL WRAPPED -->
    <section id="tab-wrapped" class="page-scroll hidden">
      <div class="page-wrap">
        <div class="card">
          <div style="display:flex; align-items:center; justify-content:space-between; gap:10px; flex-wrap:wrap;">
            <div>
              <h2 style="margin:0;">Travel Wrapped</h2>
              <div class="sub">Computed 100% locally in your browser from decrypted coordinates</div>
            </div>
            <div style="display:flex; gap:8px; align-items:center;">
              <select id="wrapYear" style="width:110px;"></select>
              <button class="sm" onclick="computeWrapped()">Generate</button>
            </div>
          </div>
        </div>
        <div class="grid-stats">
          <div class="stat"><div class="k">Total Distance</div><div id="wDist" class="v" style="color:var(--accent);">0 km</div></div>
          <div class="stat"><div class="k">Active Days</div><div id="wDays" class="v">0</div></div>
          <div class="stat"><div class="k">Total Visits</div><div id="wVisits" class="v">0</div></div>
          <div class="stat"><div class="k">Longest Day</div><div id="wLongest" class="v" style="font-size:18px;">0 km</div><div id="wLongestSub" class="sub"></div></div>
          <div class="stat"><div class="k">Farthest from Home</div><div id="wFarthest" class="v" style="color:var(--ok);">—</div></div>
        </div>
        <div class="card">
          <h2>Monthly Distance (km)</h2>
          <div id="wrapChart" class="chart-bars"></div>
        </div>
        <div class="row" style="align-items:stretch;">
          <div class="card" style="flex:1 1 300px;">
            <h2>Transport Modes</h2>
            <div id="wrapModes" class="sub">Click Generate to compute stats.</div>
          </div>
          <div class="card" style="flex:1 1 300px;">
            <h2>Top Visited Places</h2>
            <div id="wrapTopPlaces" class="sub">Add Saved Places to see your leaderboard.</div>
          </div>
        </div>
      </div>
    </section>

    <!-- SAVED PLACES -->
    <section id="tab-places" class="page-scroll hidden">
      <div class="page-wrap">
        <div class="card">
          <h2>Add Encrypted Saved Place</h2>
          <form onsubmit="savePlace(event)">
            <div class="row">
              <div><label>Name</label><input id="plName" required placeholder="Home, Office, Favorite Café"></div>
              <div>
                <label>Category</label>
                <select id="plCat">
                  <option value="home">Home</option>
                  <option value="work">Work</option>
                  <option value="gym">Gym</option>
                  <option value="food">Food / Café</option>
                  <option value="travel">Travel</option>
                  <option value="custom" selected>Custom</option>
                </select>
              </div>
              <div><label>Latitude</label><input id="plLat" type="number" step="any" required placeholder="52.5200"></div>
              <div><label>Longitude</label><input id="plLon" type="number" step="any" required placeholder="13.4050"></div>
              <div><label>Radius (m)</label><input id="plRad" type="number" min="25" max="2000" value="120"></div>
            </div>
            <div style="margin-top:10px; display:flex; gap:8px;">
              <button type="submit">Save Encrypted Place</button>
              <button type="button" class="sec" onclick="switchTab('map'); toggleMapPickPlace();">Pick on Map</button>
            </div>
          </form>
        </div>
        <div class="card">
          <h2>Your Saved Places</h2>
          <div class="table-wrap">
            <table><thead><tr><th>Name</th><th>Category</th><th>Coordinates</th><th>Radius</th><th style="text-align:right">Actions</th></tr></thead>
            <tbody id="placesBody"></tbody></table>
          </div>
        </div>
      </div>
    </section>

    <!-- TRIPS -->
    <section id="tab-trips" class="page-scroll hidden">
      <div class="page-wrap">
        <div class="card">
          <h2>Create Named Trip</h2>
          <form onsubmit="saveTrip(event)">
            <div class="row">
              <div><label>Title</label><input id="trTitle" required placeholder="Summer Roadtrip"></div>
              <div><label>Start Date</label><input id="trStart" type="date" required></div>
              <div><label>End Date</label><input id="trEnd" type="date" required></div>
              <div><label>Color</label><input id="trColor" type="color" value="#38bdf8" style="height:38px; padding:2px;"></div>
            </div>
            <div class="field" style="margin-top:8px;"><label>Notes (encrypted)</label><input id="trNotes" placeholder="Optional trip notes"></div>
            <button type="submit">Save Trip</button>
          </form>
        </div>
        <div class="card">
          <h2>Your Trips</h2>
          <div class="table-wrap">
            <table><thead><tr><th>Trip</th><th>Dates</th><th>Notes</th><th style="text-align:right">Actions</th></tr></thead>
            <tbody id="tripsBody"></tbody></table>
          </div>
        </div>
      </div>
    </section>

    <!-- IMPORT / EXPORT -->
    <section id="tab-io" class="page-scroll hidden">
      <div class="page-wrap">
        <div class="card">
          <h2>Export Decrypted Timeline</h2>
          <p class="sub" style="margin-top:0;">Exports the currently loaded points from the Map &amp; Timeline tab directly in your browser (never touches the server unencrypted).</p>
          <div style="display:flex; gap:10px; flex-wrap:wrap;">
            <button onclick="exportGPX()">Download GPX 1.1</button>
            <button class="sec" onclick="exportGeoJSON()">Download GeoJSON</button>
          </div>
        </div>
        <div class="card">
          <h2>Encrypted Import (GPX or Google Takeout / Android Timeline JSON)</h2>
          <p class="sub" style="margin-top:0;">Select a <code>.gpx</code> file, legacy Google Takeout <code>Records.json</code> / <code>Semantic Location History</code>, or modern Android on-device <code>Timeline.json</code>. Everything is parsed, encrypted with your Vault Key in the browser, and uploaded in batches of 500.</p>
          <div class="row">
            <div><label>File (.gpx / .json)</label><input id="importFile" type="file" accept=".gpx,.json,.xml"></div>
            <div><label>Minimum gap between imported points (sec)</label><input id="importGap" type="number" min="0" value="60"></div>
          </div>
          <div style="margin-top:12px; display:flex; gap:10px; align-items:center;">
            <button type="button" onclick="runImport()">Encrypt &amp; Import</button>
            <span id="importStatus" class="sub"></span>
          </div>
        </div>
      </div>
    </section>

    <!-- ADMIN -->
    <section id="tab-admin" class="page-scroll hidden">
      <div class="page-wrap">
        <div style="display:flex; justify-content:space-between; align-items:center; margin-bottom:14px; flex-wrap:wrap; gap:10px;">
          <h2 style="margin:0;">Server Administration</h2>
          <div style="display:flex; gap:8px;">
            <button class="sec sm" onclick="loadAdmin()">Refresh</button>
            <a class="btn sec sm" href="/api/admin/backup">Download SQLite Backup</a>
          </div>
        </div>
        <div class="grid-stats">
          <div class="stat"><div class="k">Users</div><div id="adUsers" class="v">0</div></div>
          <div class="stat"><div class="k">Encrypted Points</div><div id="adPts" class="v">0</div></div>
          <div class="stat"><div class="k">Recorded Days</div><div id="adDays" class="v">0</div></div>
          <div class="stat"><div class="k">Places / Trips</div><div id="adMeta" class="v">0 / 0</div></div>
          <div class="stat"><div class="k">DB Size</div><div id="adDisk" class="v">0 KB</div></div>
          <div class="stat"><div class="k">Uptime</div><div id="adUp" class="v">1m</div></div>
        </div>
        <div class="card">
          <h2>Connection Details</h2>
          <div class="code-hero" style="margin:0;">
            <div>
              <div class="sub">Server URL for Waymark Android App</div>
              <span id="adServerUrl" class="mono" style="color:var(--accent);"></span>
            </div>
            <button class="sm" type="button" onclick="copyText(document.getElementById('adServerUrl').textContent, 'Server URL copied!')">Copy URL</button>
          </div>
        </div>
        <div class="card">
          <h2>Invite Codes</h2>
          <form onsubmit="createInvite(event)">
            <div class="row">
              <div><label>Max Uses</label><select id="invUses"><option value="1">1×</option><option value="5">5×</option><option value="10">10×</option></select></div>
              <div><label>Expiration</label><select id="invExp"><option value="0">Never</option><option value="24">24 hours</option><option value="168">7 days</option><option value="720">30 days</option></select></div>
              <div><label>Role</label><select id="invRole"><option value="member" selected>Member</option><option value="admin">Admin</option></select></div>
              <div><label>Custom Code (optional)</label><input id="invCustom" placeholder="Random WMK-XXXX-XXXX"></div>
              <div style="flex:0 0 auto;"><button type="submit">+ Create Invite</button></div>
            </div>
          </form>
          <div id="newInvBanner" class="code-hero hidden">
            <span id="newInvCode" class="mono" style="color:var(--ok); font-size:18px;"></span>
            <div style="display:flex; gap:6px;">
              <button class="sm" type="button" onclick="copyText(document.getElementById('newInvCode').textContent, 'Invite code copied!')">Copy Code</button>
              <button class="sec sm" type="button" onclick="copyInviteMessage()">Copy Invite Message</button>
            </div>
          </div>
          <div class="table-wrap" style="margin-top:12px;">
            <table><thead><tr><th>Code</th><th>Used</th><th>Role</th><th>Expires</th><th style="text-align:right">Actions</th></tr></thead>
            <tbody id="adInvitesBody"></tbody></table>
          </div>
        </div>
        <div class="card">
          <h2>Users</h2>
          <div class="table-wrap">
            <table><thead><tr><th>User</th><th>Role</th><th>Vault</th><th>Created</th><th style="text-align:right">Actions</th></tr></thead>
            <tbody id="adUsersBody"></tbody></table>
          </div>
        </div>
      </div>
    </section>
  </div>
</div>

<script>
const PBKDF2_ITERS = 200000;
const VAULT_CHECK_PLAIN = 'waymark-vault-ok-v1';

let currentUser = null;
let vaultMeta = null;
let vaultKey = null;
let authIsReg = false;
let recordedDays = [];
let activePoints = [];
let savedPlaces = [];
let savedTrips = [];
let activeSegments = [];
let heatmapOn = false;
let pickPlaceMode = false;
let playTimer = null;
let playIndex = 0;

// Slippy map state (Web Mercator)
const mapState = {
  lat: 51.1657,
  lon: 10.4515,
  zoom: 5,
  style: 'carto_dark',
  dragging: false,
  lastX: 0,
  lastY: 0,
  tileCache: new Map()
};

function toast(msg, isErr) {
  const el = document.getElementById('toast');
  el.textContent = msg;
  el.className = 'toast ' + (isErr ? 'err' : 'ok');
  clearTimeout(window._toastT);
  window._toastT = setTimeout(() => { el.className = 'toast'; }, isErr ? 5500 : 3500);
}

function copyText(text, okMsg) {
  if (navigator.clipboard && window.isSecureContext) {
    navigator.clipboard.writeText(text).then(() => toast(okMsg || 'Copied!', false)).catch(() => fallbackCopy(text, okMsg));
  } else { fallbackCopy(text, okMsg); }
}
function fallbackCopy(text, okMsg) {
  const ta = document.createElement('textarea');
  ta.value = text; ta.style.position = 'fixed'; ta.style.opacity = '0';
  document.body.appendChild(ta); ta.focus(); ta.select();
  try { document.execCommand('copy'); toast(okMsg || 'Copied!', false); } catch (_) { prompt('Copy manually:', text); }
  document.body.removeChild(ta);
}

async function api(method, path, body) {
  const opts = { method: method, headers: { 'X-Waymark-CSRF': '1' }, credentials: 'same-origin' };
  if (body !== undefined) {
    opts.headers['Content-Type'] = 'application/json';
    opts.body = JSON.stringify(body);
  }
  const res = await fetch(path, opts);
  const data = await res.json().catch(() => ({}));
  if (!res.ok) throw new Error(data.error || ('HTTP ' + res.status));
  return data;
}

function b64ToBytes(b64) {
  const bin = atob(b64);
  const out = new Uint8Array(bin.length);
  for (let i = 0; i < bin.length; i++) out[i] = bin.charCodeAt(i);
  return out;
}
function bytesToB64(bytes) {
  let bin = '';
  for (let i = 0; i < bytes.length; i++) bin += String.fromCharCode(bytes[i]);
  return btoa(bin);
}
function encUTF8(s) { return new TextEncoder().encode(s); }
function decUTF8(b) { return new TextDecoder().decode(b); }
function esc(s) { return String(s).replace(/[&<>"']/g, c => ({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c])); }
function hasWebCrypto() { return Boolean(window.crypto && window.crypto.subtle); }
function localDateStr(date) {
  const d = date instanceof Date ? date : new Date(date);
  return d.getFullYear() + '-' + String(d.getMonth() + 1).padStart(2, '0') + '-' + String(d.getDate()).padStart(2, '0');
}
function safeHexColor(c) { return /^#[0-9a-fA-F]{6}$/.test(c || '') ? c : '#38bdf8'; }
function isValidCoord(lat, lon) { return Number.isFinite(lat) && Number.isFinite(lon) && lat >= -90 && lat <= 90 && lon >= -180 && lon <= 180; }

// --- Zero-Knowledge WebCrypto (exact match to Android VaultCrypto.kt) ---
async function deriveVaultKey(passphrase, saltBytes, iterations) {
  const baseKey = await crypto.subtle.importKey('raw', encUTF8(passphrase), 'PBKDF2', false, ['deriveKey']);
  return crypto.subtle.deriveKey(
    { name: 'PBKDF2', salt: saltBytes, iterations: iterations || PBKDF2_ITERS, hash: 'SHA-256' },
    baseKey,
    { name: 'AES-GCM', length: 256 },
    false,
    ['encrypt', 'decrypt']
  );
}
async function aesEncrypt(key, context, plaintextStr) {
  const nonce = crypto.getRandomValues(new Uint8Array(12));
  const aad = encUTF8('waymark:v1:' + context);
  const ctBuf = await crypto.subtle.encrypt({ name: 'AES-GCM', iv: nonce, additionalData: aad }, key, encUTF8(plaintextStr));
  return { ciphertext: bytesToB64(new Uint8Array(ctBuf)), nonce: bytesToB64(nonce) };
}
async function aesDecrypt(key, context, ciphertextB64, nonceB64) {
  const aad = encUTF8('waymark:v1:' + context);
  const ptBuf = await crypto.subtle.decrypt(
    { name: 'AES-GCM', iv: b64ToBytes(nonceB64), additionalData: aad },
    key,
    b64ToBytes(ciphertextB64)
  );
  return decUTF8(new Uint8Array(ptBuf));
}

function showView(id) {
  ['setupView', 'loginView', 'vaultView', 'appShell'].forEach(v => {
    document.getElementById(v).classList.toggle('hidden', v !== id);
  });
}

async function init() {
  const today = localDateStr(new Date());
  document.getElementById('dayInput').value = today;
  document.getElementById('trStart').value = today;
  document.getElementById('trEnd').value = today;
  const yr = new Date().getFullYear();
  const ySel = document.getElementById('wrapYear');
  ySel.innerHTML = '';
  for (let y = yr; y >= yr - 6; y--) {
    const o = document.createElement('option'); o.value = y; o.textContent = y; ySel.appendChild(o);
  }
  updateMapAttrib();
  initMapEvents();
  try {
    const st = await api('GET', '/api/admin/bootstrap-status');
    if (st.needs_setup) {
      if (st.bootstrap_invite) {
        document.getElementById('bootCode').textContent = st.bootstrap_invite;
        document.getElementById('bootCodeWrap').classList.remove('hidden');
      }
      showView('setupView');
    } else if (st.authenticated && st.user) {
      currentUser = st.user;
      await enterVaultStep();
    } else {
      showView('loginView');
    }
  } catch (e) {
    toast(e.message, true);
    showView('loginView');
  }
}

function toggleAuthMode(reg) {
  authIsReg = reg;
  document.getElementById('tabBtnSignIn').className = reg ? 'sec sm' : 'sm';
  document.getElementById('tabBtnReg').className = reg ? 'sm' : 'sec sm';
  document.getElementById('authDisplayWrap').classList.toggle('hidden', !reg);
  document.getElementById('authInviteWrap').classList.toggle('hidden', !reg);
  document.getElementById('authSubmitBtn').textContent = reg ? 'Create Account' : 'Sign In';
}

async function doSetup(ev) {
  ev.preventDefault();
  try {
    const res = await api('POST', '/api/admin/setup', {
      username: document.getElementById('setupUser').value.trim(),
      display_name: document.getElementById('setupDisplay').value.trim(),
      password: document.getElementById('setupPass').value
    });
    currentUser = res.user;
    toast('Admin account created! Now create your E2EE Vault Passphrase.', false);
    await enterVaultStep();
  } catch (e) { toast(e.message, true); }
}

async function doAuth(ev) {
  ev.preventDefault();
  try {
    const payload = {
      username: document.getElementById('authUser').value.trim(),
      password: document.getElementById('authPass').value,
      set_cookie: true
    };
    let path = '/api/auth/login';
    if (authIsReg) {
      path = '/api/auth/register';
      payload.display_name = document.getElementById('authDisplay').value.trim();
      payload.invite_code = document.getElementById('authInvite').value.trim();
    }
    const res = await api('POST', path, payload);
    currentUser = res.user;
    document.getElementById('authPass').value = '';
    await enterVaultStep();
  } catch (e) { toast(e.message, true); }
}

async function enterVaultStep() {
  const v = await api('GET', '/api/me/vault');
  vaultMeta = v.initialized ? v.vault : null;
  document.getElementById('skipToAdminBtn').classList.toggle('hidden', !currentUser.is_admin);
  const cryptoOk = hasWebCrypto();
  document.getElementById('webCryptoWarn').classList.toggle('hidden', cryptoOk);
  document.getElementById('vaultBtn').disabled = !cryptoOk;
  if (!vaultMeta) {
    document.getElementById('vaultTitle').textContent = 'Create Your E2EE Vault';
    document.getElementById('vaultDesc').textContent = 'Choose a strong Vault Passphrase (remember it or save it in your password manager). Use the same passphrase on your phone and browser.';
    document.getElementById('vaultConfirmWrap').classList.remove('hidden');
    document.getElementById('vaultBtn').textContent = 'Initialize E2EE Vault';
  } else {
    document.getElementById('vaultTitle').textContent = 'Unlock E2EE Vault';
    document.getElementById('vaultDesc').textContent = 'Enter your Vault Passphrase to decrypt your locations locally in RAM.';
    document.getElementById('vaultConfirmWrap').classList.add('hidden');
    document.getElementById('vaultBtn').textContent = 'Unlock Vault';
  }
  showView('vaultView');
}

async function doVaultSubmit(ev) {
  ev.preventDefault();
  if (!hasWebCrypto()) {
    toast('WebCrypto requires HTTPS (Reverse Proxy) or localhost.', true);
    return;
  }
  const pw = document.getElementById('vaultPass').value;
  try {
    if (!vaultMeta) {
      const pw2 = document.getElementById('vaultPass2').value;
      if (pw !== pw2) { toast('Passphrases do not match.', true); return; }
      const saltBytes = crypto.getRandomValues(new Uint8Array(16));
      const key = await deriveVaultKey(pw, saltBytes, PBKDF2_ITERS);
      const check = await aesEncrypt(key, 'vault:' + currentUser.id, VAULT_CHECK_PLAIN);
      const saved = await api('PUT', '/api/me/vault', {
        salt: bytesToB64(saltBytes), check_ct: check.ciphertext, check_iv: check.nonce, iterations: PBKDF2_ITERS
      });
      vaultMeta = saved.vault;
      vaultKey = key;
      toast('E2EE Vault initialized!', false);
    } else {
      try {
        const key = await deriveVaultKey(pw, b64ToBytes(vaultMeta.salt), vaultMeta.iterations || PBKDF2_ITERS);
        const plain = await aesDecrypt(key, 'vault:' + currentUser.id, vaultMeta.check_ct, vaultMeta.check_iv);
        if (plain !== VAULT_CHECK_PLAIN) throw new Error('Wrong Vault Passphrase');
        vaultKey = key;
      } catch (_) {
        toast('Incorrect Vault Passphrase.', true);
        return;
      }
    }
    document.getElementById('vaultPass').value = '';
    document.getElementById('vaultPass2').value = '';
    await enterAppShell(window.location.pathname.startsWith('/admin') && currentUser.is_admin ? 'admin' : 'map');
  } catch (e) {
    toast(e.message, true);
  }
}

function openWithoutVault(tab) {
  vaultKey = null;
  enterAppShell(tab);
}

async function enterAppShell(startTab) {
  document.getElementById('userLabel').textContent = '@' + currentUser.username;
  document.getElementById('adminTabBtn').classList.toggle('hidden', !currentUser.is_admin);
  const badge = document.getElementById('vaultBadge');
  if (vaultKey) { badge.textContent = 'E2EE Unlocked'; badge.className = 'badge b-ok'; }
  else { badge.textContent = 'Vault Locked'; badge.className = 'badge b-warn'; }
  showView('appShell');
  switchTab(startTab || 'map');
  if (vaultKey) {
    await Promise.all([loadPlaces(), loadTrips(), loadDays()]);
    await loadTimelineRange();
  }
  if (currentUser.is_admin && startTab === 'admin') {
    await loadAdmin();
  }
  resizeMapCanvas();
}

function lockVault() {
  vaultKey = null;
  activePoints = [];
  savedPlaces = [];
  savedTrips = [];
  stopPlayback();
  enterVaultStep();
}

async function doLogout() {
  vaultKey = null;
  currentUser = null;
  stopPlayback();
  await api('POST', '/api/auth/logout').catch(() => {});
  showView('loginView');
}

function switchTab(tab) {
  ['map', 'wrapped', 'places', 'trips', 'io', 'admin'].forEach(t => {
    document.getElementById('tab-' + t).classList.toggle('hidden', t !== tab);
    const btn = document.querySelector('.nav-tab[data-tab="' + t + '"]');
    if (btn) btn.classList.toggle('active', t === tab);
  });
  if (tab === 'map') { setTimeout(() => { resizeMapCanvas(); renderMap(); }, 30); }
  if (tab === 'admin' && currentUser && currentUser.is_admin) { loadAdmin(); }
  if (tab === 'wrapped' && vaultKey) { computeWrapped(); }
}

// --- Data Loading & Decryption ---
async function loadDays() {
  const res = await api('GET', '/api/days');
  recordedDays = res.days || [];
  const sel = document.getElementById('recordedDaysSel');
  sel.innerHTML = '<option value="">Jump to recorded day (' + recordedDays.length + ')…</option>' +
    recordedDays.map(d => '<option value="' + d.day + '">' + d.day + ' (' + d.count + ' pts)</option>').join('');
  if (recordedDays.length && !recordedDays.some(d => d.day === document.getElementById('dayInput').value)) {
    document.getElementById('dayInput').value = recordedDays[0].day;
  }
}

function pickRecordedDay() {
  const v = document.getElementById('recordedDaysSel').value;
  if (!v) return;
  document.getElementById('rangeMode').value = 'day';
  document.getElementById('dayInput').value = v;
  loadTimelineRange();
}

async function fetchAllPoints(from, to) {
  const out = [];
  let afterTs = 0, afterId = 0;
  const maxPages = 30;
  for (let page = 0; page < maxPages; page++) {
    const params = new URLSearchParams({ limit: '5000' });
    if (from) params.set('from', from);
    if (to) params.set('to', to);
    if (afterTs > 0) {
      params.set('after_ts', String(afterTs));
      params.set('after_id', String(afterId));
    }
    const res = await api('GET', '/api/points?' + params.toString());
    const rows = res.points || [];
    for (const row of rows) {
      try {
        const pt = JSON.parse(await aesDecrypt(vaultKey, 'point:' + currentUser.id + ':' + row.day_bucket, row.ciphertext, row.nonce));
        if (isValidCoord(pt.lat, pt.lon)) {
          out.push({ id: row.id, day: row.day_bucket, ts: row.recorded_at, lat: pt.lat, lon: pt.lon, alt: pt.alt || 0, acc: pt.acc || 0, spd: pt.spd || 0, act: pt.act || 'still', prov: pt.prov || 'gps' });
        }
      } catch (_) {}
    }
    if (!res.has_more || !rows.length) break;
    const last = rows[rows.length - 1];
    if (last.recorded_at === afterTs && last.id === afterId) break;
    afterTs = last.recorded_at;
    afterId = last.id;
  }
  out.sort((a, b) => a.ts - b.ts);
  return out;
}

async function loadTimelineRange() {
  if (!vaultKey) return;
  stopPlayback();
  const mode = document.getElementById('rangeMode').value;
  document.getElementById('dayPickWrap').classList.toggle('hidden', mode !== 'day');
  document.getElementById('delDayBtn').classList.toggle('hidden', mode !== 'day');
  const today = new Date();
  let from = '', to = '';
  if (mode === 'day') {
    from = document.getElementById('dayInput').value;
    to = from;
  } else if (mode === '7d') {
    const d = new Date(today.getTime() - 6 * 86400000);
    from = localDateStr(d); to = localDateStr(today);
  } else if (mode === 'month') {
    from = localDateStr(today).slice(0, 7) + '-01'; to = localDateStr(today);
  } else if (mode === 'year') {
    from = today.getFullYear() + '-01-01'; to = today.getFullYear() + '-12-31';
  }
  try {
    activePoints = filterSpikes(await fetchAllPoints(from, to));
    activeSegments = buildSegments(activePoints, savedPlaces);
    updateTimelineUI();
    fitPointsBounds();
  } catch (e) { toast(e.message, true); }
}

async function deleteSelectedDay() {
  const day = document.getElementById('dayInput').value;
  if (!day || !confirm('Delete all recorded encrypted points for ' + day + '?')) return;
  try {
    await api('DELETE', '/api/days/' + encodeURIComponent(day));
    toast('Deleted ' + day, false);
    await loadDays();
    await loadTimelineRange();
  } catch (e) { toast(e.message, true); }
}

// --- Geometry & Clustering ---
function haversineM(lat1, lon1, lat2, lon2) {
  const R = 6371000;
  const toR = Math.PI / 180;
  const dLat = (lat2 - lat1) * toR;
  const dLon = (lon2 - lon1) * toR;
  const a = Math.sin(dLat / 2) ** 2 + Math.cos(lat1 * toR) * Math.cos(lat2 * toR) * Math.sin(dLon / 2) ** 2;
  return 2 * R * Math.asin(Math.sqrt(a));
}

function classifyMode(spdMps) {
  if (spdMps < 0.7) return 'still';
  if (spdMps < 2.6) return 'walk';
  if (spdMps < 8.5) return 'bike';
  return 'drive';
}

function matchPlace(lat, lon, places) {
  let best = null, bestDist = Infinity;
  for (const p of places) {
    const d = haversineM(lat, lon, p.lat, p.lon);
    if (d <= (p.radius_m || 120) && d < bestDist) { best = p; bestDist = d; }
  }
  return best;
}

function filterSpikes(pts) {
  if (pts.length <= 2) return pts.slice();
  const sorted = pts.slice().sort((a, b) => a.ts - b.ts);
  const kept = [sorted[0]];
  for (let i = 1; i < sorted.length; i++) {
    const prev = kept[kept.length - 1];
    const cur = sorted[i];
    const dtSec = Math.max(1, (cur.ts - prev.ts) / 1000);
    const dist = haversineM(prev.lat, prev.lon, cur.lat, cur.lon);
    if (dist / dtSec <= 120 || dtSec > 3600) kept.push(cur);
  }
  return kept;
}

function buildSegments(rawPts, places) {
  const pts = filterSpikes(rawPts);
  if (!pts.length) return [];
  const segs = [];
  let cluster = [pts[0]];
  let move = [];
  let lastVisitAnchor = null;
  const flushCluster = () => {
    if (!cluster.length) return;
    const avgLat = cluster.reduce((s, p) => s + p.lat, 0) / cluster.length;
    const avgLon = cluster.reduce((s, p) => s + p.lon, 0) / cluster.length;
    const pl = matchPlace(avgLat, avgLon, places);
    segs.push({ type: 'visit', startTs: cluster[0].ts, endTs: cluster[cluster.length - 1].ts, lat: avgLat, lon: avgLon, placeName: pl ? pl.name : 'Stopped Location', category: pl ? pl.category : 'custom', count: cluster.length });
    lastVisitAnchor = cluster[cluster.length - 1];
    cluster = [];
  };
  const flushMove = (upcomingAnchor) => {
    const chain = [];
    const firstNext = move.length ? move[0] : upcomingAnchor;
    if (lastVisitAnchor && firstNext && (firstNext.ts - lastVisitAnchor.ts) < 6 * 3600000) {
      chain.push(lastVisitAnchor);
    }
    for (const m of move) chain.push(m);
    if (upcomingAnchor && chain.length && (upcomingAnchor.ts - chain[chain.length - 1].ts) < 6 * 3600000) {
      chain.push(upcomingAnchor);
    }
    if (chain.length < 2) { move = []; return; }
    let dist = 0;
    for (let i = 1; i < chain.length; i++) {
      const d = haversineM(chain[i - 1].lat, chain[i - 1].lon, chain[i].lat, chain[i].lon);
      const dt = chain[i].ts - chain[i - 1].ts;
      if (d < 200000 && dt < 6 * 3600000) dist += d;
    }
    const dur = Math.max(1000, chain[chain.length - 1].ts - chain[0].ts);
    const avgSpd = dist / (dur / 1000);
    if (dist >= 120) {
      segs.push({ type: 'move', startTs: chain[0].ts, endTs: chain[chain.length - 1].ts, distanceM: dist, mode: classifyMode(avgSpd), lat: chain[0].lat, lon: chain[0].lon });
    }
    move = [];
  };
  for (let i = 1; i < pts.length; i++) {
    const p = pts[i];
    const cLat = cluster[0].lat, cLon = cluster[0].lon;
    const d = haversineM(cLat, cLon, p.lat, p.lon);
    const dt = p.ts - cluster[cluster.length - 1].ts;
    if (d <= 90 && dt <= 3 * 3600000) {
      cluster.push(p);
    } else {
      const dur = cluster[cluster.length - 1].ts - cluster[0].ts;
      if (cluster.length >= 2 && dur >= 5 * 60000) {
        flushMove(cluster[0]);
        flushCluster();
      } else {
        move.push(...cluster);
        cluster = [];
      }
      cluster = [p];
    }
  }
  const tailDur = cluster.length ? cluster[cluster.length - 1].ts - cluster[0].ts : 0;
  if (cluster.length >= 2 && tailDur >= 5 * 60000) { flushMove(cluster[0]); flushCluster(); }
  else { move.push(...cluster); flushMove(null); }
  return segs;
}

function fmtDur(ms) {
  const m = Math.max(1, Math.round(ms / 60000));
  if (m >= 60) return Math.floor(m / 60) + 'h ' + (m % 60) + 'm';
  return m + 'm';
}
function fmtTime(ts) { return new Date(ts).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' }); }

function updateTimelineUI() {
  let totalM = 0;
  for (let i = 1; i < activePoints.length; i++) {
    const d = haversineM(activePoints[i - 1].lat, activePoints[i - 1].lon, activePoints[i].lat, activePoints[i].lon);
    const dt = (activePoints[i].ts - activePoints[i - 1].ts) / 1000;
    if (d < 200000 && dt < 6 * 3600) totalM += d;
  }
  const visits = activeSegments.filter(s => s.type === 'visit');
  document.getElementById('stDayDist').textContent = (totalM / 1000).toFixed(1) + ' km';
  document.getElementById('stDayStops').textContent = visits.length;
  document.getElementById('stDayPts').textContent = activePoints.length;

  const list = document.getElementById('timelineList');
  if (!activePoints.length) {
    list.innerHTML = '<p class="sub">No points for this range. Record locations on your Pixel or import a GPX/Takeout file.</p>';
    document.getElementById('playbackBar').classList.add('hidden');
    return;
  }
  document.getElementById('playbackBar').classList.remove('hidden');
  document.getElementById('playSlider').max = Math.max(0, activePoints.length - 1);
  document.getElementById('playSlider').value = activePoints.length - 1;
  document.getElementById('playTime').textContent = fmtTime(activePoints[activePoints.length - 1].ts);

  if (!activeSegments.length) {
    list.innerHTML = '<p class="sub">' + activePoints.length + ' points loaded (short trip or no 5m+ stops yet).</p>';
    return;
  }
  list.innerHTML = activeSegments.map(s => {
    if (s.type === 'visit') {
      return '<div class="seg-card seg-visit" onclick="panTo(' + s.lat + ',' + s.lon + ',15)">' +
        '<div style="font-weight:700; font-size:13px;">' + esc(s.placeName) + '</div>' +
        '<div class="sub">' + fmtTime(s.startTs) + ' – ' + fmtTime(s.endTs) + ' • ' + fmtDur(s.endTs - s.startTs) + '</div>' +
      '</div>';
    }
    return '<div class="seg-card seg-move" onclick="panTo(' + s.lat + ',' + s.lon + ',13)">' +
      '<div style="font-weight:600; font-size:13px; text-transform:capitalize;">' + esc(s.mode) + ' • ' + (s.distanceM / 1000).toFixed(2) + ' km</div>' +
      '<div class="sub">' + fmtTime(s.startTs) + ' – ' + fmtTime(s.endTs) + ' • ' + fmtDur(s.endTs - s.startTs) + '</div>' +
    '</div>';
  }).join('');
}

// --- Pure Canvas Web Mercator Slippy Map (Zero external JS CDNs!) ---
function latLonToWorldPx(lat, lon, z) {
  const s = 256 * Math.pow(2, z);
  const x = (lon + 180) / 360 * s;
  const sinLat = Math.sin(Math.max(-85.0511, Math.min(85.0511, lat)) * Math.PI / 180);
  const y = (0.5 - Math.log((1 + sinLat) / (1 - sinLat)) / (4 * Math.PI)) * s;
  return { x, y };
}
function worldPxToLatLon(x, y, z) {
  const s = 256 * Math.pow(2, z);
  const lon = x / s * 360 - 180;
  const n = Math.PI - 2 * Math.PI * y / s;
  const lat = 180 / Math.PI * Math.atan(0.5 * (Math.exp(n) - Math.exp(-n)));
  return { lat, lon };
}
function tileUrl(z, x, y) {
  if (mapState.style === 'carto_dark') return 'https://a.basemaps.cartocdn.com/dark_all/' + z + '/' + x + '/' + y + '.png';
  if (mapState.style === 'osm') return 'https://tile.openstreetmap.org/' + z + '/' + x + '/' + y + '.png';
  if (mapState.style === 'opentopo') return 'https://a.tile.opentopomap.org/' + z + '/' + x + '/' + y + '.png';
  return null;
}
function updateMapAttrib() {
  document.getElementById('mapAttrib').textContent = mapState.style === 'grid'
    ? 'Offline Vector Grid (0 external requests)'
    : '© OpenStreetMap contributors' + (mapState.style === 'carto_dark' ? ' © CARTO' : '');
}
function changeTileStyle() {
  mapState.style = document.getElementById('tileStyle').value;
  mapState.tileCache.clear();
  updateMapAttrib();
  renderMap();
}
function resizeMapCanvas() {
  const c = document.getElementById('mapCanvas');
  const r = c.parentElement.getBoundingClientRect();
  const dpr = window.devicePixelRatio || 1;
  c.width = Math.max(1, Math.floor(r.width * dpr));
  c.height = Math.max(1, Math.floor(r.height * dpr));
  renderMap();
}
function zoomBy(delta) {
  mapState.zoom = Math.max(2, Math.min(18, mapState.zoom + delta));
  renderMap();
}
function panTo(lat, lon, zoom) {
  mapState.lat = lat; mapState.lon = lon;
  if (zoom) mapState.zoom = Math.max(mapState.zoom, zoom);
  renderMap();
}
function fitPointsBounds() {
  if (!activePoints.length) { renderMap(); return; }
  let minLat = 90, maxLat = -90, minLon = 180, maxLon = -180;
  for (const p of activePoints) {
    if (p.lat < minLat) minLat = p.lat; if (p.lat > maxLat) maxLat = p.lat;
    if (p.lon < minLon) minLon = p.lon; if (p.lon > maxLon) maxLon = p.lon;
  }
  mapState.lat = (minLat + maxLat) / 2;
  mapState.lon = (minLon + maxLon) / 2;
  const c = document.getElementById('mapCanvas');
  const dpr = window.devicePixelRatio || 1;
  const w = Math.max(200, c.width / dpr - 80);
  const h = Math.max(200, c.height / dpr - 80);
  let bestZ = 15;
  for (let z = 16; z >= 2; z--) {
    const p1 = latLonToWorldPx(maxLat, minLon, z);
    const p2 = latLonToWorldPx(minLat, maxLon, z);
    if (Math.abs(p2.x - p1.x) <= w && Math.abs(p2.y - p1.y) <= h) { bestZ = z; break; }
  }
  mapState.zoom = bestZ;
  renderMap();
}
function toggleHeatmap() {
  heatmapOn = !heatmapOn;
  document.getElementById('heatToggleBtn').textContent = 'Heat: ' + (heatmapOn ? 'On' : 'Off');
  renderMap();
}
function toggleMapPickPlace() {
  pickPlaceMode = !pickPlaceMode;
  document.getElementById('pickPlaceBtn').textContent = pickPlaceMode ? 'Click Map…' : '+ Place';
  document.getElementById('mapCanvas').style.cursor = pickPlaceMode ? 'crosshair' : 'grab';
}

function renderMap() {
  const c = document.getElementById('mapCanvas');
  const ctx = c.getContext('2d');
  const dpr = window.devicePixelRatio || 1;
  const w = c.width / dpr, h = c.height / dpr;
  ctx.save();
  ctx.scale(dpr, dpr);
  ctx.fillStyle = '#05070b';
  ctx.fillRect(0, 0, w, h);

  const z = mapState.zoom;
  const center = latLonToWorldPx(mapState.lat, mapState.lon, z);
  const topLeftX = center.x - w / 2;
  const topLeftY = center.y - h / 2;

  // Tiles or offline grid
  if (mapState.style === 'grid') {
    ctx.strokeStyle = 'rgba(56,189,248,0.09)';
    ctx.lineWidth = 1;
    const step = 64;
    const ox = -((topLeftX % step) + step) % step;
    const oy = -((topLeftY % step) + step) % step;
    for (let x = ox; x < w; x += step) { ctx.beginPath(); ctx.moveTo(x, 0); ctx.lineTo(x, h); ctx.stroke(); }
    for (let y = oy; y < h; y += step) { ctx.beginPath(); ctx.moveTo(0, y); ctx.lineTo(w, y); ctx.stroke(); }
  } else {
    const maxTile = Math.pow(2, z);
    const tx0 = Math.floor(topLeftX / 256);
    const ty0 = Math.floor(topLeftY / 256);
    const tx1 = Math.floor((topLeftX + w) / 256);
    const ty1 = Math.floor((topLeftY + h) / 256);
    for (let tx = tx0; tx <= tx1; tx++) {
      for (let ty = ty0; ty <= ty1; ty++) {
        if (ty < 0 || ty >= maxTile) continue;
        const wx = ((tx % maxTile) + maxTile) % maxTile;
        const key = z + '/' + wx + '/' + ty;
        let img = mapState.tileCache.get(key);
        if (!img) {
          const u = tileUrl(z, wx, ty);
          if (u) {
            img = new Image();
            img.crossOrigin = 'anonymous';
            img.onload = () => renderMap();
            img.src = u;
            mapState.tileCache.set(key, img);
            if (mapState.tileCache.size > 300) {
              const firstKey = mapState.tileCache.keys().next().value;
              mapState.tileCache.delete(firstKey);
            }
          }
        }
        if (img && img.complete && img.naturalWidth > 0) {
          ctx.drawImage(img, Math.round(tx * 256 - topLeftX), Math.round(ty * 256 - topLeftY), 256, 256);
        }
      }
    }
  }

  // Saved place geofences
  for (const pl of savedPlaces) {
    const wp = latLonToWorldPx(pl.lat, pl.lon, z);
    const sx = wp.x - topLeftX, sy = wp.y - topLeftY;
    const metersPerPx = 156543.03392 * Math.cos(pl.lat * Math.PI / 180) / Math.pow(2, z);
    const rPx = Math.max(8, (pl.radius_m || 120) / metersPerPx);
    ctx.fillStyle = 'rgba(56,189,248,0.12)';
    ctx.strokeStyle = 'rgba(56,189,248,0.65)';
    ctx.lineWidth = 1.5;
    ctx.beginPath(); ctx.arc(sx, sy, rPx, 0, Math.PI * 2); ctx.fill(); ctx.stroke();
    ctx.fillStyle = '#e2e8f0';
    ctx.font = '600 11px system-ui, sans-serif';
    ctx.fillText(pl.name, sx + 8, sy + 4);
  }

  // Heatmap overlay
  if (heatmapOn && activePoints.length) {
    for (const p of activePoints) {
      const wp = latLonToWorldPx(p.lat, p.lon, z);
      const sx = wp.x - topLeftX, sy = wp.y - topLeftY;
      if (sx < -40 || sx > w + 40 || sy < -40 || sy > h + 40) continue;
      const g = ctx.createRadialGradient(sx, sy, 2, sx, sy, 24);
      g.addColorStop(0, 'rgba(56,189,248,0.32)');
      g.addColorStop(1, 'rgba(56,189,248,0)');
      ctx.fillStyle = g;
      ctx.beginPath(); ctx.arc(sx, sy, 24, 0, Math.PI * 2); ctx.fill();
    }
  } else if (activePoints.length >= 2) {
    ctx.lineWidth = 3.2;
    ctx.lineCap = 'round';
    ctx.lineJoin = 'round';
    for (let i = 1; i < activePoints.length; i++) {
      const a = activePoints[i - 1], b = activePoints[i];
      const d = haversineM(a.lat, a.lon, b.lat, b.lon);
      const dt = Math.max(1, (b.ts - a.ts) / 1000);
      if (d > 200000 || dt > 6 * 3600) continue;
      const mode = classifyMode(d / dt);
      ctx.strokeStyle = mode === 'walk' ? '#34d399' : (mode === 'bike' ? '#fbbf24' : '#38bdf8');
      const pa = latLonToWorldPx(a.lat, a.lon, z);
      const pb = latLonToWorldPx(b.lat, b.lon, z);
      ctx.beginPath();
      ctx.moveTo(pa.x - topLeftX, pa.y - topLeftY);
      ctx.lineTo(pb.x - topLeftX, pb.y - topLeftY);
      ctx.stroke();
    }
  }

  // Visit markers
  for (const seg of activeSegments) {
    if (seg.type !== 'visit') continue;
    const wp = latLonToWorldPx(seg.lat, seg.lon, z);
    const sx = wp.x - topLeftX, sy = wp.y - topLeftY;
    ctx.fillStyle = '#a78bfa';
    ctx.strokeStyle = '#000';
    ctx.lineWidth = 2;
    ctx.beginPath(); ctx.arc(sx, sy, 6, 0, Math.PI * 2); ctx.fill(); ctx.stroke();
  }

  // Active playback marker
  const sliderVal = parseInt(document.getElementById('playSlider').value, 10) || 0;
  if (activePoints.length && sliderVal >= 0 && sliderVal < activePoints.length) {
    const p = activePoints[sliderVal];
    const wp = latLonToWorldPx(p.lat, p.lon, z);
    const sx = wp.x - topLeftX, sy = wp.y - topLeftY;
    ctx.fillStyle = 'rgba(255,255,255,0.22)';
    ctx.beginPath(); ctx.arc(sx, sy, 12, 0, Math.PI * 2); ctx.fill();
    ctx.fillStyle = '#ffffff';
    ctx.strokeStyle = '#0284c7';
    ctx.lineWidth = 3;
    ctx.beginPath(); ctx.arc(sx, sy, 5.5, 0, Math.PI * 2); ctx.fill(); ctx.stroke();
  }

  ctx.restore();
}

function initMapEvents() {
  const c = document.getElementById('mapCanvas');
  const activePtrs = new Map();
  let pinchDist = 0;
  c.addEventListener('pointerdown', e => {
    if (pickPlaceMode) {
      const rect = c.getBoundingClientRect();
      const sx = e.clientX - rect.left, sy = e.clientY - rect.top;
      const center = latLonToWorldPx(mapState.lat, mapState.lon, mapState.zoom);
      const ll = worldPxToLatLon(center.x - rect.width / 2 + sx, center.y - rect.height / 2 + sy, mapState.zoom);
      document.getElementById('plLat').value = ll.lat.toFixed(6);
      document.getElementById('plLon').value = ll.lon.toFixed(6);
      pickPlaceMode = false;
      document.getElementById('pickPlaceBtn').textContent = '+ Place';
      c.style.cursor = 'grab';
      switchTab('places');
      toast('Coordinates picked from map!', false);
      return;
    }
    activePtrs.set(e.pointerId, { x: e.clientX, y: e.clientY });
    if (activePtrs.size === 1) {
      mapState.dragging = true; mapState.lastX = e.clientX; mapState.lastY = e.clientY;
    } else if (activePtrs.size === 2) {
      mapState.dragging = false;
      const pts = Array.from(activePtrs.values());
      pinchDist = Math.hypot(pts[1].x - pts[0].x, pts[1].y - pts[0].y);
    }
    try { c.setPointerCapture(e.pointerId); } catch (_) {}
  });
  c.addEventListener('pointermove', e => {
    if (activePtrs.has(e.pointerId)) activePtrs.set(e.pointerId, { x: e.clientX, y: e.clientY });
    if (activePtrs.size === 2) {
      const pts = Array.from(activePtrs.values());
      const dist = Math.hypot(pts[1].x - pts[0].x, pts[1].y - pts[0].y);
      if (pinchDist > 0 && Math.abs(dist - pinchDist) > 28) {
        zoomBy(dist > pinchDist ? 1 : -1);
        pinchDist = dist;
      }
      return;
    }
    if (!mapState.dragging) return;
    const dx = e.clientX - mapState.lastX, dy = e.clientY - mapState.lastY;
    mapState.lastX = e.clientX; mapState.lastY = e.clientY;
    const center = latLonToWorldPx(mapState.lat, mapState.lon, mapState.zoom);
    const next = worldPxToLatLon(center.x - dx, center.y - dy, mapState.zoom);
    mapState.lat = Math.max(-85, Math.min(85, next.lat));
    mapState.lon = ((next.lon + 540) % 360) - 180;
    renderMap();
  });
  const endPtr = e => {
    activePtrs.delete(e.pointerId);
    if (activePtrs.size < 2) pinchDist = 0;
    if (activePtrs.size === 0) mapState.dragging = false;
  };
  c.addEventListener('pointerup', endPtr);
  c.addEventListener('pointercancel', endPtr);
  c.addEventListener('wheel', e => {
    e.preventDefault();
    zoomBy(e.deltaY < 0 ? 1 : -1);
  }, { passive: false });
  window.addEventListener('resize', () => {
    if (!document.getElementById('tab-map').classList.contains('hidden')) resizeMapCanvas();
  });
}

function togglePlayback() {
  if (playTimer) { stopPlayback(); return; }
  if (!activePoints.length) return;
  const slider = document.getElementById('playSlider');
  playIndex = parseInt(slider.value, 10) || 0;
  if (playIndex >= activePoints.length - 1) playIndex = 0;
  document.getElementById('playBtn').textContent = '⏸ Pause';
  playTimer = setInterval(() => {
    playIndex++;
    if (playIndex >= activePoints.length) { stopPlayback(); return; }
    slider.value = playIndex;
    document.getElementById('playTime').textContent = fmtTime(activePoints[playIndex].ts);
    renderMap();
  }, 120);
}
function stopPlayback() {
  if (playTimer) { clearInterval(playTimer); playTimer = null; }
  document.getElementById('playBtn').textContent = '▶ Play';
}
function onScrub() {
  const idx = parseInt(document.getElementById('playSlider').value, 10) || 0;
  if (activePoints[idx]) document.getElementById('playTime').textContent = fmtTime(activePoints[idx].ts);
  renderMap();
}

// --- Saved Places & Trips ---
async function loadPlaces() {
  if (!vaultKey) return;
  const res = await api('GET', '/api/places');
  const out = [];
  for (const row of (res.places || [])) {
    try {
      const obj = JSON.parse(await aesDecrypt(vaultKey, 'place:' + currentUser.id, row.ciphertext, row.nonce));
      const lat = Number(obj.lat), lon = Number(obj.lon);
      if (isValidCoord(lat, lon)) {
        out.push({ id: row.id, name: obj.name || 'Place', category: obj.category || 'custom', lat, lon, radius_m: Math.max(25, Math.min(5000, Number(obj.radius_m) || 120)), notes: obj.notes || '' });
      }
    } catch (_) {}
  }
  savedPlaces = out;
  const tbody = document.getElementById('placesBody');
  tbody.innerHTML = out.length ? out.map(p => '<tr><td><strong>' + esc(p.name) + '</strong></td><td><span class="badge b-acc">' + esc(p.category) + '</span></td><td class="mono sub">' + p.lat.toFixed(5) + ', ' + p.lon.toFixed(5) + '</td><td>' + p.radius_m + ' m</td><td style="text-align:right; white-space:nowrap;"><button class="sec sm" onclick="switchTab(\'map\'); panTo(' + p.lat + ',' + p.lon + ',15);">Map</button> <button class="danger sm" onclick="delPlace(\'' + esc(p.id) + '\')">Delete</button></td></tr>').join('') : '<tr><td colspan="5" class="sub">No saved places yet.</td></tr>';
}
async function savePlace(ev) {
  ev.preventDefault();
  if (!vaultKey) return;
  const lat = parseFloat(document.getElementById('plLat').value);
  const lon = parseFloat(document.getElementById('plLon').value);
  if (!isValidCoord(lat, lon)) { toast('Latitude must be -90..90 and longitude -180..180.', true); return; }
  const payload = {
    name: document.getElementById('plName').value.trim(),
    category: document.getElementById('plCat').value,
    lat,
    lon,
    radius_m: Math.max(25, Math.min(2000, parseInt(document.getElementById('plRad').value, 10) || 120)),
    notes: ''
  };
  try {
    const enc = await aesEncrypt(vaultKey, 'place:' + currentUser.id, JSON.stringify(payload));
    await api('POST', '/api/places', enc);
    document.getElementById('plName').value = '';
    toast('Saved place encrypted & stored!', false);
    await loadPlaces();
    activeSegments = buildSegments(activePoints, savedPlaces);
    updateTimelineUI();
    renderMap();
  } catch (e) { toast(e.message, true); }
}
async function delPlace(id) {
  if (!confirm('Delete saved place?')) return;
  try {
    await api('DELETE', '/api/places/' + encodeURIComponent(id));
    await loadPlaces();
    activeSegments = buildSegments(activePoints, savedPlaces);
    updateTimelineUI();
    renderMap();
  } catch (e) { toast(e.message, true); }
}

async function loadTrips() {
  if (!vaultKey) return;
  const res = await api('GET', '/api/trips');
  const out = [];
  for (const row of (res.trips || [])) {
    try {
      const obj = JSON.parse(await aesDecrypt(vaultKey, 'trip:' + currentUser.id, row.ciphertext, row.nonce));
      out.push({ id: row.id, start_day: row.start_day, end_day: row.end_day, title: obj.title || 'Trip', notes: obj.notes || '', color: safeHexColor(obj.color) });
    } catch (_) {}
  }
  savedTrips = out;
  const tbody = document.getElementById('tripsBody');
  tbody.innerHTML = out.length ? out.map(t => '<tr><td><i class="dot" style="background:' + esc(t.color) + ';"></i><strong>' + esc(t.title) + '</strong></td><td class="sub">' + esc(t.start_day) + ' → ' + esc(t.end_day) + '</td><td class="sub">' + esc(t.notes) + '</td><td style="text-align:right; white-space:nowrap;"><button class="sec sm" onclick="viewTrip(\'' + esc(t.start_day) + '\',\'' + esc(t.end_day) + '\')">View</button> <button class="danger sm" onclick="delTrip(\'' + esc(t.id) + '\')">Delete</button></td></tr>').join('') : '<tr><td colspan="4" class="sub">No trips yet.</td></tr>';
}
async function saveTrip(ev) {
  ev.preventDefault();
  if (!vaultKey) return;
  const startDay = document.getElementById('trStart').value;
  const endDay = document.getElementById('trEnd').value;
  if (endDay < startDay) { toast('End date cannot be before start date.', true); return; }
  const payload = { title: document.getElementById('trTitle').value.trim(), notes: document.getElementById('trNotes').value.trim(), color: safeHexColor(document.getElementById('trColor').value) };
  try {
    const enc = await aesEncrypt(vaultKey, 'trip:' + currentUser.id, JSON.stringify(payload));
    await api('POST', '/api/trips', { start_day: startDay, end_day: endDay, ciphertext: enc.ciphertext, nonce: enc.nonce });
    document.getElementById('trTitle').value = ''; document.getElementById('trNotes').value = '';
    toast('Trip saved!', false);
    await loadTrips();
  } catch (e) { toast(e.message, true); }
}
async function viewTrip(startDay, endDay) {
  if (!vaultKey) return;
  try {
    switchTab('map');
    stopPlayback();
    document.getElementById('rangeMode').value = 'all';
    document.getElementById('dayPickWrap').classList.add('hidden');
    document.getElementById('delDayBtn').classList.add('hidden');
    activePoints = filterSpikes(await fetchAllPoints(startDay, endDay));
    activeSegments = buildSegments(activePoints, savedPlaces);
    updateTimelineUI();
    fitPointsBounds();
    toast('Showing trip ' + startDay + ' → ' + endDay, false);
  } catch (e) { toast(e.message, true); }
}
async function delTrip(id) {
  if (!confirm('Delete trip?')) return;
  try {
    await api('DELETE', '/api/trips/' + encodeURIComponent(id));
    await loadTrips();
  } catch (e) { toast(e.message, true); }
}

// --- Travel Wrapped ---
async function computeWrapped() {
  if (!vaultKey) return;
  const year = document.getElementById('wrapYear').value;
  try {
    const pts = filterSpikes(await fetchAllPoints(year + '-01-01', year + '-12-31'));
    const daySet = new Set();
    const dayDist = {};
    const monthDist = new Array(12).fill(0);
    const modeDist = { walk: 0, bike: 0, drive: 0 };
    const home = savedPlaces.find(p => p.category === 'home');
    let totalM = 0, farthestM = 0;

    for (let i = 0; i < pts.length; i++) {
      daySet.add(pts[i].day);
      if (home) {
        const fh = haversineM(home.lat, home.lon, pts[i].lat, pts[i].lon);
        if (fh > farthestM) farthestM = fh;
      }
      if (i > 0) {
        const d = haversineM(pts[i - 1].lat, pts[i - 1].lon, pts[i].lat, pts[i].lon);
        const dt = Math.max(1, (pts[i].ts - pts[i - 1].ts) / 1000);
        if (d < 200000 && dt < 6 * 3600) {
          totalM += d;
          dayDist[pts[i].day] = (dayDist[pts[i].day] || 0) + d;
          const mIdx = Math.max(0, Math.min(11, parseInt(pts[i].day.slice(5, 7), 10) - 1));
          monthDist[mIdx] += d;
          const m = classifyMode(d / dt);
          if (m !== 'still') modeDist[m] += d;
        }
      }
    }
    let bestDay = '', bestM = 0;
    for (const k in dayDist) { if (dayDist[k] > bestM) { bestM = dayDist[k]; bestDay = k; } }
    const segs = buildSegments(pts, savedPlaces);
    const visitCounts = {};
    let totalVisits = 0;
    for (const s of segs) {
      if (s.type === 'visit') { totalVisits++; visitCounts[s.placeName] = (visitCounts[s.placeName] || 0) + 1; }
    }
    document.getElementById('wDist').textContent = (totalM / 1000).toFixed(1) + ' km';
    document.getElementById('wDays').textContent = daySet.size;
    document.getElementById('wVisits').textContent = totalVisits;
    document.getElementById('wLongest').textContent = (bestM / 1000).toFixed(1) + ' km';
    document.getElementById('wLongestSub').textContent = bestDay || '';
    document.getElementById('wFarthest').textContent = home ? ((farthestM / 1000).toFixed(1) + ' km') : 'Set Home';

    const mLabels = ['Jan','Feb','Mar','Apr','May','Jun','Jul','Aug','Sep','Oct','Nov','Dec'];
    const maxM = Math.max(1, ...monthDist);
    document.getElementById('wrapChart').innerHTML = monthDist.map((v, i) => {
      const pct = Math.round((v / maxM) * 100);
      return '<div class="chart-col"><div class="chart-val">' + (v > 0 ? Math.round(v / 1000) : '') + '</div><div class="chart-bar" style="height:' + Math.max(2, pct) + '%;"></div><div class="chart-lbl">' + mLabels[i] + '</div></div>';
    }).join('');

    const modeSum = Math.max(1, modeDist.walk + modeDist.bike + modeDist.drive);
    const modeSpec = [['Walk', modeDist.walk, '#34d399'], ['Bike', modeDist.bike, '#fbbf24'], ['Drive / Transit', modeDist.drive, '#38bdf8']];
    document.getElementById('wrapModes').innerHTML = modeSpec.map(x => {
      const pct = Math.round(x[1] / modeSum * 100);
      return '<div style="margin-bottom:10px;"><div style="display:flex; justify-content:space-between;"><strong>' + x[0] + '</strong><span>' + (x[1] / 1000).toFixed(1) + ' km (' + pct + '%)</span></div><div class="bar-track"><div class="bar-fill" style="width:' + pct + '%; background:' + x[2] + ';"></div></div></div>';
    }).join('');

    const topArr = Object.entries(visitCounts).sort((a, b) => b[1] - a[1]).slice(0, 6);
    document.getElementById('wrapTopPlaces').innerHTML = topArr.length ? topArr.map(e => '<div style="display:flex; justify-content:space-between; padding:5px 0; border-bottom:1px solid var(--border);"><span>' + esc(e[0]) + '</span><strong>' + e[1] + ' visits</strong></div>').join('') : '<span class="sub">No stops recorded in ' + year + '.</span>';
  } catch (e) { toast(e.message, true); }
}

// --- Export & Encrypted Import ---
function downloadBlob(content, filename, mime) {
  const a = document.createElement('a');
  a.href = URL.createObjectURL(new Blob([content], { type: mime }));
  a.download = filename; a.click();
  setTimeout(() => URL.revokeObjectURL(a.href), 5000);
}
function exportGPX() {
  if (!activePoints.length) { toast('Load points on the Map tab first.', true); return; }
  const clean = filterSpikes(activePoints);
  const lines = ['<?xml version="1.0" encoding="UTF-8"?>', '<gpx version="1.1" creator="Waymark" xmlns="http://www.topografix.com/GPX/1/1">', '  <trk><name>Waymark Export</name><trkseg>'];
  for (let i = 0; i < clean.length; i++) {
    const p = clean[i];
    if (i > 0) {
      const prev = clean[i - 1];
      const d = haversineM(prev.lat, prev.lon, p.lat, p.lon);
      const dt = (p.ts - prev.ts) / 1000;
      if (d > 200000 || dt > 6 * 3600) lines.push('  </trkseg><trkseg>');
    }
    lines.push('    <trkpt lat="' + p.lat.toFixed(6) + '" lon="' + p.lon.toFixed(6) + '"><ele>' + (p.alt || 0).toFixed(1) + '</ele><time>' + new Date(p.ts).toISOString() + '</time></trkpt>');
  }
  lines.push('  </trkseg></trk>', '</gpx>');
  downloadBlob(lines.join('\n'), 'waymark-export.gpx', 'application/gpx+xml');
}
function exportGeoJSON() {
  if (!activePoints.length) { toast('Load points on the Map tab first.', true); return; }
  const geo = {
    type: 'FeatureCollection',
    features: [{
      type: 'Feature',
      properties: { name: 'Waymark Timeline', points: activePoints.length },
      geometry: { type: 'LineString', coordinates: activePoints.map(p => [p.lon, p.lat, p.alt || 0]) }
    }]
  };
  downloadBlob(JSON.stringify(geo, null, 2), 'waymark-export.geojson', 'application/geo+json');
}
function parseLatLngStr(str) {
  if (!str || typeof str !== 'string') return null;
  const cleaned = str.replace(/^geo:/i, '').replace(/°/g, '').trim();
  const parts = cleaned.split(',');
  if (parts.length < 2) return null;
  const lat = parseFloat(parts[0].trim()), lon = parseFloat(parts[1].trim());
  return isValidCoord(lat, lon) ? { lat, lon } : null;
}
function parseAnyTs(v) {
  if (typeof v === 'number' && Number.isFinite(v)) return v > 1e12 ? v : v * 1000;
  if (typeof v === 'string') {
    if (/^\d+$/.test(v.trim())) { const n = parseInt(v.trim(), 10); return n > 1e12 ? n : n * 1000; }
    const ms = Date.parse(v);
    if (!isNaN(ms)) return ms;
  }
  return NaN;
}
async function runImport() {
  if (!vaultKey) { toast('Unlock your E2EE Vault first.', true); return; }
  const file = document.getElementById('importFile').files[0];
  if (!file) { toast('Choose a .gpx or .json file first.', true); return; }
  const gapMs = (parseInt(document.getElementById('importGap').value, 10) || 0) * 1000;
  const st = document.getElementById('importStatus');
  st.textContent = 'Parsing file locally…';
  try {
    const text = await file.text();
    let parsed = [];
    const pushPt = (lat, lon, ts, alt, acc, prov) => {
      if (isValidCoord(lat, lon) && Number.isFinite(ts) && ts > 0) {
        parsed.push({ lat, lon, alt: Number.isFinite(alt) ? alt : 0, acc: Number.isFinite(acc) ? acc : 25, ts: Math.round(ts), prov });
      }
    };
    if (file.name.toLowerCase().endsWith('.gpx') || text.trim().startsWith('<')) {
      const xml = new DOMParser().parseFromString(text, 'application/xml');
      const nodes = xml.querySelectorAll('trkpt, rtept, wpt');
      for (const el of nodes) {
        const lat = parseFloat(el.getAttribute('lat'));
        const lon = parseFloat(el.getAttribute('lon'));
        const tEl = el.querySelector('time');
        const eEl = el.querySelector('ele');
        const ts = tEl ? Date.parse(tEl.textContent) : Date.now();
        pushPt(lat, lon, ts, eEl ? parseFloat(eEl.textContent) : 0, 10, 'gpx');
      }
    } else {
      const j = JSON.parse(text);
      // 1) Legacy Records.json / Location History.json
      for (const row of (j.locations || [])) {
        if (row.latitudeE7 !== undefined && row.longitudeE7 !== undefined) {
          pushPt(row.latitudeE7 / 1e7, row.longitudeE7 / 1e7, parseAnyTs(row.timestampMs || row.timestamp), row.altitude || 0, row.accuracy || 25, 'takeout');
        }
      }
      // 2) Legacy Semantic Location History (timelineObjects)
      for (const obj of (j.timelineObjects || [])) {
        if (obj.placeVisit && obj.placeVisit.location) {
          const loc = obj.placeVisit.location;
          const dur = obj.placeVisit.duration || {};
          if (loc.latitudeE7 !== undefined && loc.longitudeE7 !== undefined) {
            const lat = loc.latitudeE7 / 1e7, lon = loc.longitudeE7 / 1e7;
            const sTs = parseAnyTs(dur.startTimestampMs || dur.startTimestamp);
            const eTs = parseAnyTs(dur.endTimestampMs || dur.endTimestamp);
            pushPt(lat, lon, sTs, 0, 30, 'takeout');
            if (Number.isFinite(eTs) && eTs > sTs) pushPt(lat, lon, eTs, 0, 30, 'takeout');
          }
        }
        if (obj.activitySegment) {
          const seg = obj.activitySegment;
          const rawPts = (seg.simplifiedRawPath && seg.simplifiedRawPath.points) || [];
          for (const rp of rawPts) {
            if (rp.latE7 !== undefined && rp.lngE7 !== undefined) {
              pushPt(rp.latE7 / 1e7, rp.lngE7 / 1e7, parseAnyTs(rp.timestampMs || rp.timestamp), 0, rp.accuracyMeters || 25, 'takeout');
            }
          }
          if (!rawPts.length && seg.duration) {
            const sTs = parseAnyTs(seg.duration.startTimestampMs || seg.duration.startTimestamp);
            const eTs = parseAnyTs(seg.duration.endTimestampMs || seg.duration.endTimestamp);
            if (seg.startLocation && seg.startLocation.latitudeE7 !== undefined) pushPt(seg.startLocation.latitudeE7 / 1e7, seg.startLocation.longitudeE7 / 1e7, sTs, 0, 30, 'takeout');
            if (seg.endLocation && seg.endLocation.latitudeE7 !== undefined) pushPt(seg.endLocation.latitudeE7 / 1e7, seg.endLocation.longitudeE7 / 1e7, eTs, 0, 30, 'takeout');
          }
        }
      }
      // 3) Modern 2024+ Android on-device Timeline.json (semanticSegments)
      for (const seg of (j.semanticSegments || [])) {
        if (Array.isArray(seg.timelinePath)) {
          for (const tp of seg.timelinePath) {
            const ll = parseLatLngStr(tp.point);
            if (ll) pushPt(ll.lat, ll.lon, parseAnyTs(tp.time), 0, 25, 'timeline');
          }
        }
        if (seg.visit && seg.visit.topCandidate && seg.visit.topCandidate.placeLocation) {
          const ll = parseLatLngStr(seg.visit.topCandidate.placeLocation.latLng);
          if (ll) {
            const sTs = parseAnyTs(seg.startTime), eTs = parseAnyTs(seg.endTime);
            pushPt(ll.lat, ll.lon, sTs, 0, 30, 'timeline');
            if (Number.isFinite(eTs) && eTs > sTs) pushPt(ll.lat, ll.lon, eTs, 0, 30, 'timeline');
          }
        }
        if (seg.activity) {
          const sLL = seg.activity.start && parseLatLngStr(seg.activity.start.latLng);
          const eLL = seg.activity.end && parseLatLngStr(seg.activity.end.latLng);
          if (sLL) pushPt(sLL.lat, sLL.lon, parseAnyTs(seg.startTime), 0, 30, 'timeline');
          if (eLL) pushPt(eLL.lat, eLL.lon, parseAnyTs(seg.endTime), 0, 30, 'timeline');
        }
      }
    }
    parsed.sort((a, b) => a.ts - b.ts);
    const filtered = [];
    let lastTs = -Infinity;
    for (const p of parsed) {
      if (p.ts - lastTs >= gapMs) { filtered.push(p); lastTs = p.ts; }
    }
    if (!filtered.length) { st.textContent = 'No valid location entries found.'; return; }
    let inserted = 0, dups = 0;
    for (let i = 0; i < filtered.length; i += 500) {
      const chunk = filtered.slice(i, i + 500);
      st.textContent = 'Encrypting & uploading ' + (i + chunk.length) + ' / ' + filtered.length + '…';
      const payloadPts = [];
      for (const p of chunk) {
        const day = localDateStr(p.ts);
        const enc = await aesEncrypt(vaultKey, 'point:' + currentUser.id + ':' + day, JSON.stringify({ lat: p.lat, lon: p.lon, alt: p.alt, acc: p.acc, spd: 0, brg: 0, act: 'still', prov: p.prov, bat: 0, chg: false }));
        payloadPts.push({ client_uid: 'imp-' + p.ts + '-' + Math.round(p.lat * 1e5) + '-' + Math.round(p.lon * 1e5), device_id: 'web-import', recorded_at: p.ts, day_bucket: day, ciphertext: enc.ciphertext, nonce: enc.nonce });
      }
      const res = await api('POST', '/api/points/batch', { points: payloadPts });
      inserted += res.inserted; dups += res.duplicates;
    }
    st.textContent = 'Done! Imported ' + inserted + ' new points (' + dups + ' duplicates skipped).';
    toast('Import complete!', false);
    await loadDays();
  } catch (e) { st.textContent = 'Error: ' + e.message; toast(e.message, true); }
}

// --- Admin Dashboard ---
function fmtBytes(b) { if (b >= 1048576) return (b / 1048576).toFixed(1) + ' MB'; if (b >= 1024) return Math.round(b / 1024) + ' KB'; return b + ' B'; }
function fmtUp(s) { if (s >= 86400) return Math.floor(s / 86400) + 'd ' + Math.floor((s % 86400) / 3600) + 'h'; if (s >= 3600) return Math.floor(s / 3600) + 'h ' + Math.floor((s % 3600) / 60) + 'm'; return Math.max(1, Math.floor(s / 60)) + 'm'; }
function fmtDate(ms) { return ms ? new Date(ms).toLocaleDateString() : 'Never'; }

async function loadAdmin() {
  try {
    document.getElementById('adServerUrl').textContent = window.location.origin;
    const data = await api('GET', '/api/admin/overview');
    const st = data.stats;
    document.getElementById('adUsers').textContent = st.users_count;
    document.getElementById('adPts').textContent = st.points_count;
    document.getElementById('adDays').textContent = st.days_count;
    document.getElementById('adMeta').textContent = st.places_count + ' / ' + st.trips_count;
    document.getElementById('adDisk').textContent = fmtBytes(st.db_bytes || 0);
    document.getElementById('adUp').textContent = fmtUp(st.uptime_seconds || 0);

    const invs = data.invites || [];
    document.getElementById('adInvitesBody').innerHTML = invs.length ? invs.map(inv => {
      const done = inv.used_count >= inv.max_uses;
      return '<tr><td class="mono">' + esc(inv.code) + ' ' + (done ? '<span class="badge b-warn">Used</span>' : '<span class="badge b-ok">Active</span>') + '</td><td>' + inv.used_count + '/' + inv.max_uses + '</td><td>' + (inv.grants_admin ? 'Admin' : 'Member') + '</td><td class="sub">' + fmtDate(inv.expires_at) + '</td><td style="text-align:right; white-space:nowrap;"><button class="sec sm" onclick="copyText(\'' + esc(inv.code) + '\',\'Copied!\')">Copy</button> <button class="danger sm" onclick="delInvite(\'' + esc(inv.code) + '\')">Delete</button></td></tr>';
    }).join('') : '<tr><td colspan="5" class="sub">No invite codes.</td></tr>';

    const us = data.users || [];
    document.getElementById('adUsersBody').innerHTML = us.map(u => {
      const self = u.id === currentUser.id;
      const roleBtn = self ? '' : ' <button class="sec sm" onclick="toggleRole(\'' + esc(u.id) + '\',' + (!u.is_admin) + ')">' + (u.is_admin ? 'Demote' : 'Make Admin') + '</button>';
      const delBtn = self ? '' : ' <button class="danger sm" onclick="delUser(\'' + esc(u.id) + '\',\'' + esc(u.username) + '\')">Delete</button>';
      return '<tr><td><strong>' + esc(u.display_name) + '</strong> <span class="sub">@' + esc(u.username) + (self ? ' (you)' : '') + '</span></td><td>' + (u.is_admin ? '<span class="badge b-acc">Admin</span>' : 'Member') + '</td><td>' + (u.vault_ready ? '<span class="badge b-ok">E2EE Active</span>' : '<span class="badge b-warn">Pending</span>') + '</td><td class="sub">' + fmtDate(u.created_at) + '</td><td style="text-align:right; white-space:nowrap;"><button class="sec sm" onclick="resetPw(\'' + esc(u.id) + '\',\'' + esc(u.username) + '\')">Reset PW</button>' + roleBtn + delBtn + '</td></tr>';
    }).join('');
  } catch (e) { toast(e.message, true); }
}

async function createInvite(ev) {
  ev.preventDefault();
  try {
    const res = await api('POST', '/api/invites', {
      max_uses: parseInt(document.getElementById('invUses').value, 10) || 1,
      expires_hours: parseInt(document.getElementById('invExp').value, 10) || 0,
      grants_admin: document.getElementById('invRole').value === 'admin',
      code: document.getElementById('invCustom').value.trim()
    });
    document.getElementById('invCustom').value = '';
    document.getElementById('newInvCode').textContent = res.invite.code;
    document.getElementById('newInvBanner').classList.remove('hidden');
    copyText(res.invite.code, 'Created & copied ' + res.invite.code);
    await loadAdmin();
  } catch (e) { toast(e.message, true); }
}
function copyInviteMessage() {
  const code = document.getElementById('newInvCode').textContent.trim();
  const msg = 'Waymark Invite\nServer: ' + window.location.origin + '\nInvite Code: ' + code;
  copyText(msg, 'Invite message copied!');
}
async function delInvite(code) {
  if (!confirm('Delete invite ' + code + '?')) return;
  try { await api('DELETE', '/api/invites/' + encodeURIComponent(code)); await loadAdmin(); }
  catch (e) { toast(e.message, true); }
}
async function resetPw(id, uname) {
  const pw = prompt('New password for @' + uname + ' (min. 8 chars):');
  if (!pw || pw.length < 8) return;
  try {
    await api('POST', '/api/admin/users/' + encodeURIComponent(id) + '/password', { password: pw });
    toast('Password updated.', false);
  } catch (e) { toast(e.message, true); }
}
async function toggleRole(id, isAdmin) {
  try { await api('PUT', '/api/admin/users/' + encodeURIComponent(id) + '/role', { is_admin: isAdmin }); await loadAdmin(); }
  catch (e) { toast(e.message, true); }
}
async function delUser(id, uname) {
  if (!confirm('Permanently delete @' + uname + ' and all encrypted location data?')) return;
  try { await api('DELETE', '/api/admin/users/' + encodeURIComponent(id)); await loadAdmin(); }
  catch (e) { toast(e.message, true); }
}

init();
</script>
</body>
</html>
`
