// orOS USB: a System button in orOS's top bar with Wi-Fi, sound, battery,
// install to disk and power. It talks to the computer through bg.js and
// the oros-system native host.
//
// orOS Portable and the orOS desktop apps load the same extension; there
// the launcher is the native host. Its status says platform "portable"
// and lists in "caps" the parts this computer offers (sound, screen,
// power, sleep, exit, window, report, update, web, wifi); only those are
// shown, the power commands ask first, and the window can switch between
// full screen and a window. Without "caps" (orOS USB) everything stays
// as it was.
(() => {
  if (window.top !== window) return;

  // orOS's on-screen keyboard (osk.js) reads this: the kiosk has no system
  // keyboard, so on a touch screen it opens by itself and its top-bar
  // button is always there.
  document.documentElement.setAttribute("data-oros-kiosk", "usb");
  // orOS's Quick settings (qsettings.js) leaves its Network button to our
  // Wi-Fi button in its panel (see "Quick settings" below).
  document.documentElement.setAttribute("data-oros-qs-sys", "1");
  // Users on one stick or computer (the launcher's sign-in window): orOS
  // signs out by sending what is unsynced, telling the launcher, then
  // firing "oros-signout"; closing every window here ends the user's
  // browser, and the launcher shows the sign-in window again.
  document.documentElement.setAttribute("data-oros-signout", "1");
  document.addEventListener("oros-signout", () => { chrome.runtime.sendMessage({ cmd: "session.exit" }, () => void chrome.runtime.lastError); });

  // orOS already is the system here: no browser "Install app" prompt (it
  // only opened an empty window in the kiosk).
  window.addEventListener("beforeinstallprompt", (e) => {
    e.preventDefault();
    e.stopImmediatePropagation();
  }, true);

  const TEXT = {
    en: {
      system: "System", wifi: "Wi-Fi", wired: "Wired network", connectedTo: "Connected to {n}",
      notConnected: "Not connected", wifiOff: "Wi-Fi is off", networks: "Show networks",
      searching: "Searching…", none: "No networks found", password: "Password", showPw: "Show password", hidePw: "Hide password", connect: "Connect",
      connecting: "Connecting…", connected: "Connected", sound: "Sound", mute: "Mute", unmute: "Unmute",
      noSound: "No sound device found", battery: "Battery {p}%", charging: "charging",
      energy: "Energy", prof_power_saver: "Energy saver", prof_balanced: "Balanced", prof_performance: "Performance",
      energyHint: "orOS's Energy saver in Quick settings (also on by itself when the battery runs low) switches to Energy saver and back to your choice here.",
      install: "Install orOS on this computer", installTitle: "Install orOS on this computer",
      installText: "orOS will start from this disk without the USB stick. Everything on the disk you choose is erased: other systems, files and settings.",
      noDisks: "No internal disk of 8 GB or more was found.",
      keepData: "Copy my orOS data from this stick", understand: "I understand that everything on this disk will be erased",
      beside: "Next to Windows on {d} · {g} GB free", besideUnderstand: "I understand that orOS goes into the free space and the computer starts orOS first, with Windows in its menu. If Windows uses BitLocker, I have the recovery key at hand.",
      besideRoom: "To keep Windows on {d}, make at least 24 GB free in Windows first (Disk Management › Shrink volume), then come back.",
      installNow: "Erase and install", back: "Back", installing: "Installing… do not turn off the computer.",
      installed: "orOS is installed. Shut down, remove the USB stick, then turn the computer on.",
      encrypt: "Encrypt my data with a passphrase",
      encryptNote: "orOS asks for it every time the computer starts. Without it nobody can read your files and settings, not even you: there is no way to recover it, so keep it safe.",
      passphrase: "Passphrase (at least 10 characters)", passphraseAgain: "The same passphrase again",
      passShort: "The passphrase needs at least 10 characters.", passDiffer: "The two passphrases differ.",
      passAscii: "Use only Latin letters, digits, spaces and symbols: while the computer starts the keyboard is English (US), so other letters could not be typed.",
      failed: "Install failed: {e}", restart: "Restart", shutdown: "Shut down", close: "Close",
      disks: "Disks", downloads: "Downloads", diskInternal: "This computer", diskUsb: "USB",
      hfDocuments: "Documents", hfDownloads: "Downloads", hfPictures: "Pictures", hfMusic: "Music", hfVideos: "Videos", hfDesktop: "Desktop",
      diskOpen: "Open", diskClose: "Close", diskNone: "No other disks. A USB stick appears here when you plug it in.",
      disksHint: "Disks open read-only in the Internet window. orOS's own files are in the Files app.",
      disksHintFiles: "Disks open in Files › This computer. Windows disks are read-only.", diskReadOnly: "read-only",
      report: "Problem report", reportMaking: "Preparing the report…", reportSaved: "Saved in Downloads: {f}. You can attach it to a message from the Internet window.",
      update: "System update", updateCheck: "Check for updates", updateNone: "This is the newest system ({v}).",
      updateAvail: "New system {v} ({mb} MB). Your files and settings stay.", updateNow: "Download and install",
      updating: "Downloading the new system… {p}%", updated: "Done. Restart to start the new system.",
      updateNoPersist: "Updates need a persistence partition on the stick.",
      updateAuto: "Download new systems by themselves", updateAutoHint: "Security fixes for the browser and the system arrive within a day, not only once a month. Never on a metered connection; the new system starts at the next restart.",
      updateReady: "A new system ({v}) is ready, with security fixes. It starts at the next restart.",
      error: "Error: {e}", web: "Internet", webTitle: "Open a web browser window (minimize or close it to return to orOS)",
      tor: "Tor", torTitle: "Open Tor Browser for private browsing (close it to return to orOS)",
      torAsk: "The first time, Tor Browser (about 110 MB) is downloaded from torproject.org and checked. Continue?",
      torAskNoPersist: "This stick has no persistence partition, so Tor Browser is downloaded again after every restart.",
      torGetting: "Getting Tor Browser… {p}%", torError: "Tor Browser could not be set up: {e}",
      torSection: "Tor Browser", torRemove: "Remove Tor Browser", torRemoveHint: "Frees about 400 MB. The Tor button downloads it again when you need it.",
      torRemoveAsk: "Remove Tor Browser with its bookmarks and settings?", torRemoved: "Tor Browser was removed.",
      claudeSection: "Claude desktop", claudeHint: "Anthropic's Claude app, opened over orOS. It is downloaded from Anthropic only when you ask; sign in there with your own Claude account.",
      claudeAsk: "Claude desktop is downloaded from Anthropic (downloads.claude.ai) and checked against Anthropic's signature. It is Anthropic's app, under Anthropic's terms, and you sign in with your own Claude account. Continue?",
      claudeInstall: "Install Claude desktop", claudeOpen: "Open Claude desktop", claudeRemove: "Remove Claude desktop", claudeNewer: "Check for a newer version",
      osdVolume: "Volume", osdMic: "Microphone", osdBright: "Brightness", osdMuted: "muted",
      pwrAsk: "Shut down the computer?", pwrAuto: "It shuts down by itself in {s} s.", pwrOff: "Shut down", pwrRestart: "Restart", pwrCancel: "Cancel",
      claudeRemoveAsk: "Remove Claude desktop? Your sign-in on this computer stays.", claudeRemoved: "Claude desktop was removed.",
      claudeGetting: "Getting Claude desktop… {p}%", claudeVersion: "Installed: version {v}.", claudeError: "Claude desktop could not be set up: {e}",
      claudeNoPersist: "This stick has no persistence partition, so Claude desktop cannot be kept. Open claude.ai in the Internet window instead.",
      claudeNoOS: "Claude desktop does not run on this computer.",
      screen: "Screen", brightness: "Brightness", time: "Time", timeZone: "Time zone",
      timeSynced: "The clock is set from the internet.", timeNotSynced: "The clock is set from the internet once you are online.",
      timeZoneInstall: "Time zone of this computer",
      bt: "Bluetooth", btFind: "Find devices", btSearching: "Searching for 10 seconds… put the device in pairing mode.",
      btVisibleNow: "This computer is visible as «{n}» for 3 minutes, so you can also pair from the phone.",
      btAskCode: "{d} wants to pair. Pair only if it shows the same code: {k}", btAskPlain: "{d} wants to pair with this computer.",
      btRefuse: "Refuse",
      btFileAsk: "{d} wants to send you «{f}» ({s}). It goes to Downloads.", btAccept: "Accept", btDecline: "Decline",
      btNone: "No new devices found. Is the device in pairing mode?", btPair: "Pair", btPairing: "Pairing…",
      btPasskey: "Type {k} on the keyboard, then press Enter.", btConnect: "Connect", btDisconnect: "Disconnect",
      btForget: "Forget", btConnected: "connected", btNoPaired: "No paired devices.", btOff: "Bluetooth is off", btHard: "Bluetooth is switched off by this computer's wireless key or switch (often Fn and a key with an aeroplane or an antenna). Turn it on there, then here.",
      printers: "Printers", printTest: "Test page", printSent: "Test page sent to {p}.",
      diskPhone: "Phone or tablet", phoneHint: "A phone appears here when it is plugged in, unlocked and set to File transfer.",
      cards: "Card readers", cardIn: "Card inserted", cardOut: "No card", cardHint: "Sites that ask for a certificate offer the card's, and the browser asks for its PIN.",
      fw: "Firmware", fwCheck: "Check for firmware", fwChecking: "Checking…", fwNone: "All devices have the newest firmware.",
      fwUpdate: "Update", fwAsk: "Update {d} to {v}? It can take a few minutes. Keep the computer plugged in and do not unplug the device.",
      fwYes: "Yes, update", fwNo: "Not now", fwBusy: "Updating {d}…", fwDone: "Updated.", fwDoneReboot: "Updated. It takes effect when the computer starts again.",
      fwWait: "Install orOS on the computer first: the stick cannot update this firmware.", fwReboot: "at the next start", fwHint: "Firmware comes signed by the device makers through the LVFS (fwupd.org).",
      dev: "Developer mode", devHint: "A terminal and Linux boxes for writing code. The system itself stays as it is: programs go into a box (Debian, Ubuntu, Fedora or Arch), where you are the administrator and install with apt, dnf or pacman. Boxes share your home folder and stay with your files.", devTerm: "Terminal", devBoxes: "Linux boxes", devNoBoxes: "No box yet.", devNew: "New box", devName: "Name", devMake: "Make", devOpen: "Open", devRemove: "Remove", devRemoveAsk: "Remove the box \u201c{n}\u201d and everything installed in it? Your home folder stays.", devMaking: "Making \u201c{n}\u201d: the first time it downloads the system, which can take a few minutes\u2026", devMade: "\u201c{n}\u201d is ready. Open starts it (the first start sets it up).", devBadName: "Use small Latin letters, digits and -, starting with a letter.", devExists: "A box with this name exists.", devMissing: "This system has no terminal or boxes yet; a System update brings them.", devOffKeeps: "Turning it off keeps your boxes.",
      td: "File automations", tdHint: "Small jobs that keep your folders tidy, every 10 minutes while you are signed in. All are off until you turn one on. They never delete or replace a file: a name that is taken becomes \u201cname (2)\u201d. Files still downloading or changed in the last 3 minutes wait, and at most 40 files move each time.",
      td_downloads: "Sort Downloads", td_downloadsHint: "New files in Downloads go into a folder of their kind inside Downloads (Documents, Pictures, Audio, Video, Archives, Programs, Other).",
      td_desktop: "Sort the Desktop", td_desktopHint: "The same for files on the Desktop.",
      td_receipts: "Invoices and receipts", td_receiptsHint: "A PDF in Downloads whose name has one of these words goes to Documents \u203a Invoices \u203a year-month.", tdWords: "Words, separated by commas",
      td_archive: "Archive old downloads", td_archiveHint: "Files in Downloads' kind folders untouched for this many days go to Downloads \u203a Archive \u203a year.", tdDays: "Days",
      td_checksum: "Check downloads", td_checksumHint: "A file with a .sha256 file beside it is checked once; the answer is in the list below.",
      td_screenshots: "Screenshots by month", td_screenshotsHint: "Screenshots go into a folder per month inside Pictures \u203a Screenshots.",
      td_renders: "Copy new renders", td_rendersHint: "New audio files in the folder you name are copied (not moved) to Music \u203a Renders, so orOS Drive and Studio see them.", tdFrom: "Folder in your home folder, e.g. REAPER Media",
      tdSave: "Save", tdSaved: "Saved.", tdNow: "Run now", tdNoFolder: "That folder is not in your home folder.", tdLog: "Latest runs", tdNone: "Nothing has been moved yet.",
      bk: "Backup", bkHint: "Copies your home folder (orOS's data, the apps' settings, your folders) onto a disk you plug in. Caches, Steam games and apps from the catalog are left out: they come back by themselves. To make a new stick with everything, use Install with the new stick as the disk and tick \u201cCopy my orOS data from this stick\u201d.",
      bkNoDisk: "Plug in a disk or stick and open it in Files to back up here.", bkTo: "Back up to {d}", bkRunning: "Backing up… {p}%",
      bkDone: "Backup made.", bkNoRoom: "Not enough free space on that disk.", bkRestore: "Put back", bkOld: "Backups found",
      bkItem: "{d} · {u} · {s}", bkAsk: "Put back this backup? Its files replace the ones of the same name in your home folder when orOS starts again; files it does not have stay. Continue?",
      bkUnpack: "Preparing the backup… {p}%", bkReady: "Ready. orOS starts again to put the files in place.",
      wm: "From Windows", wmHint: "Copies Documents, Pictures, Music, Videos, Downloads and Desktop from a Windows disk opened in Files into the same folders here. Nothing on Windows changes and nothing here is overwritten: a file with the same name comes beside it as \u201cname (Windows)\u201d.",
      wmItem: "{u} on {d}", wmCopy: "Copy", wmRunning: "Copying from Windows… {p}%", wmDone: "Copied {c} files from Windows.", wmSkipped: "{s} could not be read (for example files kept only in OneDrive).",
      printNone: "No printers yet. Printers that support AirPrint or IPP Everywhere appear by themselves when they are on the same network or plugged in by USB. For any other printer, use Find printers.",
      printFind: "Find printers", printFinding: "Looking for printers on USB and on the network…",
      printFoundNone: "No other printers found. Check that the printer is on and plugged in, or on this network, or add it by its address.",
      printAdd: "Add", printAdding: "Adding {p}…", printAdded: "{p} was added. Print a test page to check it.",
      printNoDriver: "orOS has no driver for this printer", printUsb: "USB", printNet: "Network",
      printAddr: "Printer address, e.g. 192.168.1.20", printAddrBtn: "Add by address",
      printRemove: "Remove", printRemoveAsk: "Remove the printer {p}?",
      printHint: "Print from any app with Ctrl+P.",
      qsReboot: "Restart the computer", qsMore: "Printers, disks, update…", volume: "Volume",
      bridgeCode: "orOS Bridge pairing code: type it in orOS Studio",
      gt: "Game tools", gtHint: "MangoHud shows frames per second, temperatures and load over a game; gamescope runs a game at a lower resolution scaled up, with a frame limit (in Steam: Properties › Launch options \u201cgamescope -f -- %command%\u201d).", gtInstall: "Install MangoHud and gamescope", gtRunning: "Installing game tools\u2026 {p}%", gtReady: "MangoHud and gamescope are installed.", gtOverlay: "Overlay in every game",
      gamesLib: "Game library on another disk", gamesLibHint: "Games take a lot of space. Choose a disk formatted for Linux (ext4, btrfs or xfs), 16 GB or more: orOS opens it at every start.",
      gamesLibOn: "Games go to {d}, folder {p}. In Steam add it once under Settings › Storage › Add drive; in Heroic or Lutris choose it as the install folder.",
      gamesLibAway: "The game disk {d} is not plugged in.", gamesLibUse: "Use for games", gamesLibOff: "Stop using it for games",
      gamesLibHere: "Games go on the orOS disk, which has {f} GB free. Nothing to do unless you need more room.", gamesLibHereNoFree: "Games go on the orOS disk. Nothing to do unless you need more room.",
      gamesLibNone: "For more room, plug in a second disk formatted for Linux (ext4, btrfs or xfs), 16 GB or more. Disks formatted for Windows (NTFS, exFAT) cannot keep Windows games working.",
      gamesLibAsk: "Use {d} for games? Nothing on it is erased; orOS adds a Games folder.",
      sc: "Software Center", scOpen: "Software Center", scLine: "Programs, games, drivers and tools beyond orOS's own apps.", scClose: "Close",
      scShelves: "Shelves", scHome: "Home", scInstalled: "Installed", scNoneInstalled: "Nothing installed yet.", scAll: "All programs",
      scHint: "Only programs we tried on orOS. For most jobs orOS's own apps come first: a card says when one of them does the same.",
      scShelf_games: "Games", scAbout_games: "Game stores, Windows games and the tools for them.",
      scShelf_sound: "Sound and music", scAbout_sound: "REAPER and your Windows plugins.",
      scShelf_ai: "Artificial intelligence", scAbout_ai: "Open models on this computer, and Claude's own app.",
      scShelf_privacy: "Privacy and internet", scAbout_privacy: "Tor Browser, add-ons for the Internet window and Proton Mail Bridge.",
      scShelf_drivers: "Graphics card and drivers", scAbout_drivers: "Your graphics card and NVIDIA's own driver.",
      scShelf_dev: "Developers", scAbout_dev: "A terminal and Linux boxes for writing code.",
      scShelf_languages: "Languages", scAbout_languages: "Spell checking, keyboards, voices and more for the languages you write in, kept on this disk.",
      langsTitle: "Languages for your texts", langsHint: "Choose them in orOS Settings › Language & search. What you add stays on this disk and works without internet; the browser checks spelling in them from its next start.",
      langsOpen: "Open Languages in Settings", langsHave: "Browser dictionaries on this disk: {a}.", langsNone: "No browser dictionaries added yet: Greek and English are always there.",
      scInOros: "In orOS: {a}", scFirst: "Try orOS's own first", scFirstHint: "These orOS apps do the same job, with nothing to install.", scOpenOros: "Open {a}",
      scInstalledTag: "Installed", scSize: "{s} GB", scTorOpen: "Open Tor Browser",
      scShelf_tools: "Tools", scAbout_tools: "Programs orOS's apps use on this computer for the heavy work: PDF, pictures, video, documents, 3D.",
      toolsHint: "orOS's apps call these by themselves when they are here (through orOS Bridge, only named jobs, never other commands); without them the apps work in the browser.",
      toolUsedIn: "Used in: {a}", toolExtra: "A whole program: you open it yourself, like any program on this computer.", toolBuiltIn: "Part of orOS USB", toolGuide: "Guide", toolInstall: "Install", toolRemove: "Remove",
      toolAsk: "Install {n} ({s} GB) into your home folder?", toolRemoveAsk: "Remove {n}? orOS's apps then do this job in the browser again.",
      toolOutdated: "A newer version came with this system.", toolUpdate: "Update",
      soft: "Software", softHint: "Programs tried on orOS. They install onto this stick, stay after a restart and update by themselves.",
      console: "Console mode", consoleHint: "Steam's Big Picture alone on the screen, for the television and a controller. To come back to orOS: Power › Exit Steam.",
      consoleStart: "Start console mode", consoleBoot: "Start the computer in console mode", consoleNoSteam: "Install Steam first: console mode is Steam's Big Picture.",
      softGames: "Games and game stores", softApps: "Programs",
      softBridgeHint: "Open it once and sign in to Proton. Then add your Proton address in orOS Mail with the password Bridge shows (Mailbox details). Bridge starts by itself with orOS.",
      softAddons: "Add-ons for the Internet window",
      aimgSection: "Downloaded programs (AppImage)", aimgHint: "AppImage programs in Downloads or on the Desktop open here with one click.", aimgNone: "No AppImage in Downloads or on the Desktop.", aimgAsk: "Open {n}? It is a program from the internet: open it only if you trust where it came from.",
      softInstall: "Install", softOpen: "Open", softRemove: "Remove {n}", softUpdate: "Update all now",
      softGetting: "Installing {n}… {p}%", softRemoving: "Removing {n}…", softUpdating: "Updating… {p}%",
      softAsk: "{n} is downloaded from Flathub (about {s} GB with what it needs) and installed onto this stick. Continue?",
      softRemoveAsk: "Remove {n}? Its settings and saved games in the home folder stay.",
      softError: "That did not work: {e}", softNoSpace: "Not enough free space: about {s} GB is needed.",
      softFree: "{f} GB is free.", softSizing: "Checking the real size…",
      scEnOnly: "English only", scEnOnlyAsk: "Its own menus are in English only: no Greek translation exists yet.",
      softNoPersist: "Programs need a stick with a persistence partition (or orOS installed on the computer): without one they would be gone at shutdown.",
      softOwner: "Only the stick's owner adds or removes programs and add-ons.",
      softAddonOn: "On", softAddonHint: "The add-on installs in the Internet window in a few seconds and updates by itself; turn it off to remove it.", softAddonWaiting: "Not in the Internet window yet. If it is still missing after a restart of orOS, send a problem report.",
      softMore: "More choices", softFree: "Free space: {f} GB",
      proton: "GE-Proton", protonHint: "Proton with extra game fixes, often what a game on an NVIDIA card needs. In Steam pick it once per game: Properties › Compatibility › GE-Proton (orOS); from then on that game always runs the newest one.",
      protonHave: "Installed: {v}", protonNone: "Not installed yet.", protonUpdate: "Update GE-Proton", protonInstall: "Install GE-Proton",
      protonAsk: "The newest GE-Proton (about 500 MB, about 1.5 GB unpacked) is downloaded from GitHub (GloriousEggroll/proton-ge-custom) and checked. Continue?",
      protonGetting: "Getting GE-Proton… {p}%", protonDone: "GE-Proton is up to date. If Steam is open, restart it to see a new version.",
      protonAuto: "Download new GE-Proton versions automatically", protonAutoHint: "Once a day when orOS starts, only when a new version came out.",
      protonRemove: "Remove GE-Proton (orOS)", protonRemoveAsk: "Remove GE-Proton (orOS)? Games set to it go back to Steam's own Proton. Versions from ProtonPlus stay.",
      protonNoSteam: "Steam is not installed.",
      wpSection: "Windows plugins (VST)", wpHint: "Windows VST3 and CLAP plugins in orOS Studio and REAPER (VST2 in REAPER), through Wine and yabridge. Plugins with iLok or online activation usually do not work.",
      wpInstall: "Set up ({s} MB)", wpGetting: "Setting up Windows plugins… {p}%", wpVersion: "{v}",
      wpFiles: "Installers and plugins in Downloads", wpNoFiles: "Download a plugin's Windows installer (.exe, .msi), a .zip, or a .vst3/.clap/.dll file into Downloads; it shows here.",
      wpAdd: "Install", wpAdding: "Installing… an installer's window may open over orOS.", wpDone: "Done. In Studio press Look for plugins.",
      wpPlugins: "Windows plugins: {n}", wpNone: "No Windows plugins yet.", wpRemove: "Remove Windows plugins",
      wpRemoveAsk: "Remove Wine, yabridge and every Windows plugin installed here?", wpNoPersist: "Needs a stick with a persistence partition.",
      rpHint: "Cockos' REAPER for Linux, downloaded from reaper.fm, with NULL JSFX in its Effects. It sees the same plugins as Studio, Windows plugins too. Sound: in REAPER's Preferences › Audio › Device choose JACK or ALSA; both go through PipeWire, so Low latency sets its buffer too. REAPER is Cockos' program with its own licence.",
      rpInstall: "Download REAPER ({s} MB)", rpGetting: "Downloading REAPER… {p}%", rpVersion: "REAPER {v} · NULL JSFX {n}",
      rpOpen: "Open REAPER", rpUpdate: "Update REAPER and NULL JSFX", rpRemove: "Remove REAPER",
      rpRemoveAsk: "Remove REAPER? Its settings, projects and NULL JSFX stay.",
      drShared: "orOS Drive here is called “oros”, like every orOS stick before, so their folders mix in orOS › Drive/oros. This stick's own name is “{n}”.",
      drRename: "Use “{n}”", drRenameAsk: "Rename orOS Drive here to “{n}”? Its folders then sync into orOS › Drive/{n} (the first sync only adds). Nothing is deleted: the old Drive/oros folder stays in orOS for you to tidy.",
      drRenamed: "orOS Drive is now “{n}”.",
      drHint: "Your orOS Vault on this stick: mirrored folders, and the whole orOS disk as the folder ~/orOS (Settings › The orOS disk as a folder), so REAPER can open and save projects there, e.g. in Music/Projects. Sign in with the Dropbox orOS syncs with and unlock with your sync passphrase.",
      drSetUp: "Set up orOS Drive", drOpen: "orOS Drive settings", drRunning: "orOS Drive {v} runs.", drStopped: "orOS Drive {v} is set up and starts with orOS.",
      drDisk: "The orOS disk: {p}",
      lowLat: "Low latency (Studio)", lowLatBuf: "Buffer", lowLatMs: "{n} samples · {ms} ms",
      lowLatHint: "For recording and playing live through orOS Studio, orOS Bridge or REAPER: a small sound buffer for every program and the processor at full speed. Uses more battery.",
      lowLatRestart: "The rest (the kernel's low latency) works from the next start.", lowLatRestartNow: "Restart now",
      lowLatKernel: "The kernel runs in low latency.",
      gpu: "Graphics card", gpuCards: "{n}", gpuOffload: "Games on the strong graphics card",
      gpuOffloadHint: "On a laptop with two cards, games use the stronger one and orOS the one that saves battery.",
      nvInstall: "Install NVIDIA's driver ({s} MB)", nvHint: "NVIDIA's own driver gives games full speed. Without it the open nouveau driver is used.",
      nvAsk: "NVIDIA's driver ({s} MB) is downloaded from orOS's official release, checked, and used from the next start. Continue?",
      nvAskSB: "NVIDIA's driver ({s} MB) is downloaded from orOS's official release and checked. Because Secure Boot is on, the computer must trust the orOS key once: at the next start a blue screen asks for a code that orOS shows you here. Continue?",
      nvGetting: "Getting NVIDIA's driver… {p}%", nvOn: "NVIDIA's driver {v} is in use.",
      nvRestart: "NVIDIA's driver is installed. It is used from the next start.",
      nvMok: "One more step at the next start: a blue screen appears. Choose Enroll MOK › Continue › Yes, type this code, then choose Reboot.",
      nvMokCode: "Code: {c}", nvRestartNow: "Restart now",
      nvNotLoaded: "NVIDIA's driver is installed but the open driver is in use: {w}",
      nvHung: "A start with NVIDIA's driver stopped while the driver was loading, so orOS removed it and uses the computer without it. You can install it again to try once more.",
      nvOld: "This NVIDIA card (Kepler: GeForce 600 and 700) needs NVIDIA's 470 driver, which cannot draw orOS's desktop (it lacks GBM, which Wayland needs; NVIDIA added it in 495). It runs with the open nouveau driver: fine for the desktop, video and older games.",
      nvRemove: "Remove NVIDIA's driver", nvRemoveAsk: "Remove NVIDIA's driver? The open driver is used from the next start.",
      nvNoPersist: "NVIDIA's driver needs a stick with a persistence partition (or orOS installed on the computer).",
      nvUpdate: "This system's NVIDIA driver comes with the next System update, or install it again here.",
      ai: "Local AI", aiHint: "Free AI for orOS's Assistant that runs on this computer: it works without internet, and what you write never leaves the computer.",
      aiInstall: "Install local AI (about {s} GB)", aiGetting: "Setting up local AI… {p}%",
      aiKeepUsing: "You can keep using orOS. The Assistant starts using it by itself when it is ready.",
      aiAsk: "About {s} GB is downloaded once from the official sources and checked. On a slow connection this takes a while; you can keep using orOS. Continue?",
      aiAskModel: "About {s} GB is downloaded and checked. Continue?",
      aiReady: "Ready. The Assistant uses it by itself. It is slower than online AI, especially on older computers.",
      aiMore: "More choices", aiNeedsMem: "needs {g} GB of memory", aiModel: "Model", aiRec: "recommended", aiSizes: "Tiny,Small,Medium,Large",
      aiModelHint: "Bigger models answer better but more slowly and need more memory.",
      aiAdd: "Download this model", aiNoModel: "No model yet.", aiModels: "On this computer: {m}",
      aiGPU: "Use the graphics card", aiGPUHint: "Faster with a supported card. Turn it off if answers fail or the screen misbehaves.",
      aiNoPersist: "Local AI needs a stick with a persistence partition (or orOS installed on the computer): without one it would fill the memory and be gone at shutdown.",
      aiOwner: "Only the owner can install or remove the local AI.",
      aiError: "Local AI could not be set up: {e}", aiFree: "{f} GB free on this disk.",
      aiStopped: "Local AI is not running.", aiStartBtn: "Start",
      aiForget: "Remove {m}", aiForgetAsk: "Remove the model {m}?", aiRemove: "Remove local AI",
      aiRemoveAsk: "Remove the local AI with all its models?", aiRemoved: "Local AI was removed.",
    },
    el: {
      system: "Σύστημα", wifi: "Wi-Fi", wired: "Ενσύρματο δίκτυο", connectedTo: "Συνδεδεμένο στο {n}",
      notConnected: "Χωρίς σύνδεση", wifiOff: "Το Wi-Fi είναι κλειστό", networks: "Εμφάνιση δικτύων",
      searching: "Αναζήτηση…", none: "Δεν βρέθηκαν δίκτυα", password: "Κωδικός", showPw: "Εμφάνιση κωδικού", hidePw: "Απόκρυψη κωδικού", connect: "Σύνδεση",
      connecting: "Σύνδεση…", connected: "Συνδέθηκε", sound: "Ήχος", mute: "Σίγαση", unmute: "Ήχος ανοιχτός",
      noSound: "Δεν βρέθηκε συσκευή ήχου", battery: "Μπαταρία {p}%", charging: "φορτίζει",
      energy: "Ενέργεια", prof_power_saver: "Εξοικονόμηση", prof_balanced: "Ισορροπία", prof_performance: "Απόδοση",
      energyHint: "Η Εξοικονόμηση ενέργειας του orOS στις Γρήγορες ρυθμίσεις (ανάβει και μόνη της όταν πέφτει η μπαταρία) περνά σε Εξοικονόμηση και γυρίζει μετά στην επιλογή σου εδώ.",
      install: "Εγκατάσταση του orOS σε αυτόν τον υπολογιστή", installTitle: "Εγκατάσταση του orOS σε αυτόν τον υπολογιστή",
      installText: "Το orOS θα ξεκινά από αυτόν τον δίσκο χωρίς το USB stick. Ό,τι υπάρχει στον δίσκο που θα διαλέξεις σβήνεται: άλλα συστήματα, αρχεία και ρυθμίσεις.",
      noDisks: "Δεν βρέθηκε εσωτερικός δίσκος 8 GB ή μεγαλύτερος.",
      keepData: "Αντιγραφή των δεδομένων μου του orOS από αυτό το stick", understand: "Καταλαβαίνω ότι θα σβηστούν όλα όσα υπάρχουν σε αυτόν τον δίσκο",
      beside: "Δίπλα στα Windows στο {d} · {g} GB ελεύθερα", besideUnderstand: "Καταλαβαίνω ότι το orOS μπαίνει στον ελεύθερο χώρο και ο υπολογιστής ξεκινά πρώτα το orOS, με τα Windows στο μενού του. Αν τα Windows έχουν BitLocker, έχω πρόχειρο το κλειδί ανάκτησης.",
      besideRoom: "Για να κρατήσεις τα Windows στο {d}, άδειασε πρώτα τουλάχιστον 24 GB στα Windows (Διαχείριση δίσκων › Συρρίκνωση τόμου) και έλα ξανά.",
      installNow: "Διαγραφή και εγκατάσταση", back: "Πίσω", installing: "Εγκατάσταση… μην κλείσεις τον υπολογιστή.",
      installed: "Το orOS εγκαταστάθηκε. Κλείσε τον υπολογιστή, βγάλε το USB stick και άνοιξέ τον ξανά.",
      encrypt: "Κρυπτογράφηση των δεδομένων μου με κωδικό",
      encryptNote: "Το orOS τον ζητά σε κάθε εκκίνηση του υπολογιστή. Χωρίς αυτόν κανείς δεν διαβάζει τα αρχεία και τις ρυθμίσεις σου, ούτε κι εσύ: δεν ανακτάται με κανέναν τρόπο, οπότε φύλαξέ τον καλά.",
      passphrase: "Κωδικός (τουλάχιστον 10 χαρακτήρες)", passphraseAgain: "Ο ίδιος κωδικός ξανά",
      passShort: "Ο κωδικός θέλει τουλάχιστον 10 χαρακτήρες.", passDiffer: "Οι δύο κωδικοί διαφέρουν.",
      passAscii: "Μόνο λατινικά γράμματα, ψηφία, κενά και σύμβολα: όσο ξεκινά ο υπολογιστής το πληκτρολόγιο είναι αγγλικό (US), οπότε άλλα γράμματα δεν θα γράφονταν.",
      failed: "Η εγκατάσταση απέτυχε: {e}", restart: "Επανεκκίνηση", shutdown: "Τερματισμός", close: "Κλείσιμο",
      disks: "Δίσκοι", downloads: "Λήψεις", diskInternal: "Αυτός ο υπολογιστής", diskUsb: "USB",
      hfDocuments: "Έγγραφα", hfDownloads: "Λήψεις", hfPictures: "Εικόνες", hfMusic: "Μουσική", hfVideos: "Βίντεο", hfDesktop: "Επιφάνεια εργασίας",
      diskOpen: "Άνοιγμα", diskClose: "Κλείσιμο", diskNone: "Δεν υπάρχουν άλλοι δίσκοι. Ένα USB stick εμφανίζεται εδώ μόλις το συνδέσεις.",
      disksHint: "Οι δίσκοι ανοίγουν μόνο για ανάγνωση στο παράθυρο Internet. Τα αρχεία του ίδιου του orOS είναι στην εφαρμογή Αρχεία.",
      disksHintFiles: "Οι δίσκοι ανοίγουν στα Αρχεία › Αυτός ο υπολογιστής. Οι δίσκοι των Windows είναι μόνο για ανάγνωση.", diskReadOnly: "μόνο ανάγνωση",
      report: "Αναφορά προβλήματος", reportMaking: "Ετοιμάζεται η αναφορά…", reportSaved: "Αποθηκεύτηκε στις Λήψεις: {f}. Μπορείς να το επισυνάψεις σε μήνυμα από το παράθυρο Internet.",
      update: "Ενημέρωση συστήματος", updateCheck: "Έλεγχος για ενημερώσεις", updateNone: "Έχεις το νεότερο σύστημα ({v}).",
      updateAvail: "Νέο σύστημα {v} ({mb} MB). Τα αρχεία και οι ρυθμίσεις σου μένουν.", updateNow: "Λήψη και εγκατάσταση",
      updating: "Λήψη του νέου συστήματος… {p}%", updated: "Έτοιμο. Κάνε επανεκκίνηση για να ξεκινήσει το νέο σύστημα.",
      updateNoPersist: "Οι ενημερώσεις χρειάζονται διαμέρισμα persistence στο stick.",
      updateAuto: "Λήψη νέων συστημάτων αυτόματα", updateAutoHint: "Οι διορθώσεις ασφαλείας του browser και του συστήματος έρχονται μέσα σε μία μέρα, όχι μόνο μία φορά τον μήνα. Ποτέ σε σύνδεση με χρέωση ανά MB· το νέο σύστημα ξεκινά στην επόμενη επανεκκίνηση.",
      updateReady: "Ένα νέο σύστημα ({v}) είναι έτοιμο, με διορθώσεις ασφαλείας. Ξεκινά στην επόμενη επανεκκίνηση.",
      error: "Σφάλμα: {e}", web: "Internet", webTitle: "Άνοιγμα παραθύρου για το διαδίκτυο (ελαχιστοποίησέ το ή κλείσ' το για να γυρίσεις στο orOS)",
      tor: "Tor", torTitle: "Άνοιγμα του Tor Browser για ιδιωτική περιήγηση (κλείσ' το για να γυρίσεις στο orOS)",
      torAsk: "Την πρώτη φορά το Tor Browser (περίπου 110 MB) κατεβαίνει από το torproject.org και ελέγχεται. Συνέχεια;",
      torAskNoPersist: "Αυτό το stick δεν έχει persistence partition, οπότε το Tor Browser κατεβαίνει ξανά μετά από κάθε επανεκκίνηση.",
      torGetting: "Λήψη του Tor Browser… {p}%", torError: "Το Tor Browser δεν μπόρεσε να εγκατασταθεί: {e}",
      torSection: "Tor Browser", torRemove: "Αφαίρεση του Tor Browser", torRemoveHint: "Ελευθερώνει περίπου 400 MB. Το κουμπί Tor το κατεβάζει ξανά όταν το χρειαστείς.",
      torRemoveAsk: "Να αφαιρεθεί το Tor Browser μαζί με τους σελιδοδείκτες και τις ρυθμίσεις του;", torRemoved: "Το Tor Browser αφαιρέθηκε.",
      claudeSection: "Claude desktop", claudeHint: "Η εφαρμογή Claude της Anthropic, που ανοίγει πάνω από το orOS. Κατεβαίνει από την Anthropic μόνο όταν το ζητήσεις· εκεί συνδέεσαι με τον δικό σου λογαριασμό Claude.",
      claudeAsk: "Το Claude desktop κατεβαίνει από την Anthropic (downloads.claude.ai) και ελέγχεται με την υπογραφή της Anthropic. Είναι εφαρμογή της Anthropic, με τους όρους της Anthropic, και συνδέεσαι με τον δικό σου λογαριασμό Claude. Συνέχεια;",
      claudeInstall: "Εγκατάσταση του Claude desktop", claudeOpen: "Άνοιγμα του Claude desktop", claudeRemove: "Αφαίρεση του Claude desktop", claudeNewer: "Έλεγχος για νεότερη έκδοση",
      osdVolume: "Ένταση", osdMic: "Μικρόφωνο", osdBright: "Φωτεινότητα", osdMuted: "σίγαση",
      pwrAsk: "Τερματισμός του υπολογιστή;", pwrAuto: "Κλείνει μόνος του σε {s} δευτ.", pwrOff: "Τερματισμός", pwrRestart: "Επανεκκίνηση", pwrCancel: "Άκυρο",
      claudeRemoveAsk: "Να αφαιρεθεί το Claude desktop; Η σύνδεσή σου σε αυτόν τον υπολογιστή μένει.", claudeRemoved: "Το Claude desktop αφαιρέθηκε.",
      claudeGetting: "Λήψη του Claude desktop… {p}%", claudeVersion: "Εγκατεστημένη έκδοση {v}.", claudeError: "Το Claude desktop δεν μπόρεσε να εγκατασταθεί: {e}",
      claudeNoPersist: "Αυτό το stick δεν έχει persistence, οπότε το Claude desktop δεν μπορεί να μείνει. Άνοιξε το claude.ai στο παράθυρο Internet.",
      claudeNoOS: "Το Claude desktop δεν τρέχει σε αυτόν τον υπολογιστή.",
      screen: "Οθόνη", brightness: "Φωτεινότητα", time: "Ώρα", timeZone: "Ζώνη ώρας",
      timeSynced: "Η ώρα ρυθμίζεται από το διαδίκτυο.", timeNotSynced: "Η ώρα θα ρυθμιστεί από το διαδίκτυο μόλις συνδεθείς.",
      timeZoneInstall: "Ζώνη ώρας αυτού του υπολογιστή",
      bt: "Bluetooth", btFind: "Εύρεση συσκευών", btSearching: "Αναζήτηση για 10 δευτερόλεπτα… βάλε τη συσκευή σε λειτουργία σύζευξης.",
      btVisibleNow: "Ο υπολογιστής φαίνεται ως «{n}» για 3 λεπτά, οπότε μπορείς να κάνεις σύζευξη και από το κινητό.",
      btAskCode: "Το {d} ζητά σύζευξη. Προχώρα μόνο αν δείχνει τον ίδιο κωδικό: {k}", btAskPlain: "Το {d} ζητά σύζευξη με αυτόν τον υπολογιστή.",
      btRefuse: "Απόρριψη",
      btFileAsk: "Το {d} θέλει να σου στείλει «{f}» ({s}). Θα μπει στις Λήψεις.", btAccept: "Αποδοχή", btDecline: "Απόρριψη",
      btNone: "Δεν βρέθηκαν νέες συσκευές. Είναι η συσκευή σε λειτουργία σύζευξης;", btPair: "Σύζευξη", btPairing: "Σύζευξη…",
      btPasskey: "Πληκτρολόγησε {k} στο πληκτρολόγιο και πάτα Enter.", btConnect: "Σύνδεση", btDisconnect: "Αποσύνδεση",
      btForget: "Διαγραφή", btConnected: "συνδεδεμένο", btNoPaired: "Δεν υπάρχουν συζευγμένες συσκευές.", btOff: "Το Bluetooth είναι κλειστό", btHard: "Το Bluetooth το έχει κλείσει το πλήκτρο ή ο διακόπτης ασύρματων του υπολογιστή (συχνά Fn και ένα πλήκτρο με αεροπλάνο ή κεραία). Άνοιξέ το από εκεί και μετά εδώ.",
      printers: "Εκτυπωτές", printTest: "Δοκιμαστική σελίδα", printSent: "Η δοκιμαστική σελίδα στάλθηκε στον {p}.",
      diskPhone: "Κινητό ή tablet", phoneHint: "Ένα κινητό εμφανίζεται εδώ όταν είναι συνδεδεμένο, ξεκλείδωτο και σε Μεταφορά αρχείων.",
      cards: "Αναγνώστες καρτών", cardIn: "Υπάρχει κάρτα", cardOut: "Χωρίς κάρτα", cardHint: "Οι ιστότοποι που ζητούν πιστοποιητικό προτείνουν αυτό της κάρτας και ο browser ζητά το PIN της.",
      fw: "Υλικολογισμικό", fwCheck: "Έλεγχος για υλικολογισμικό", fwChecking: "Έλεγχος…", fwNone: "Όλες οι συσκευές έχουν το νεότερο υλικολογισμικό.",
      fwUpdate: "Ενημέρωση", fwAsk: "Ενημέρωση του {d} στην έκδοση {v}; Μπορεί να πάρει λίγα λεπτά. Κράτα τον υπολογιστή στην πρίζα και μην αποσυνδέσεις τη συσκευή.",
      fwYes: "Ναι, ενημέρωση", fwNo: "Όχι τώρα", fwBusy: "Ενημέρωση του {d}…", fwDone: "Ενημερώθηκε.", fwDoneReboot: "Ενημερώθηκε. Ισχύει από την επόμενη εκκίνηση του υπολογιστή.",
      fwWait: "Εγκατέστησε πρώτα το orOS στον υπολογιστή: από το stick αυτό το υλικολογισμικό δεν ενημερώνεται.", fwReboot: "στην επόμενη εκκίνηση", fwHint: "Το υλικολογισμικό έρχεται υπογεγραμμένο από τους κατασκευαστές μέσω του LVFS (fwupd.org).",
      dev: "Λειτουργία προγραμματιστή", devHint: "Τερματικό και κουτιά Linux για να γράφεις κώδικα. Το ίδιο το σύστημα μένει ως έχει: τα προγράμματα μπαίνουν σε ένα κουτί (Debian, Ubuntu, Fedora ή Arch), όπου είσαι διαχειριστής και εγκαθιστάς με apt, dnf ή pacman. Τα κουτιά μοιράζονται τον προσωπικό σου φάκελο και μένουν μαζί με τα αρχεία σου.", devTerm: "Τερματικό", devBoxes: "Κουτιά Linux", devNoBoxes: "Κανένα κουτί ακόμα.", devNew: "Νέο κουτί", devName: "Όνομα", devMake: "Δημιουργία", devOpen: "Άνοιγμα", devRemove: "Αφαίρεση", devRemoveAsk: "Να αφαιρεθεί το κουτί «{n}» και ό,τι εγκαταστάθηκε μέσα του; Ο προσωπικός σου φάκελος μένει.", devMaking: "Δημιουργία του «{n}»: την πρώτη φορά κατεβαίνει το σύστημα, που μπορεί να πάρει λίγα λεπτά…", devMade: "Το «{n}» είναι έτοιμο. Το Άνοιγμα το ξεκινά (η πρώτη φορά το στήνει).", devBadName: "Μικρά λατινικά γράμματα, ψηφία και -, με γράμμα στην αρχή.", devExists: "Υπάρχει ήδη κουτί με αυτό το όνομα.", devMissing: "Αυτό το σύστημα δεν έχει ακόμα τερματικό και κουτιά· τα φέρνει μια Ενημέρωση συστήματος.", devOffKeeps: "Όταν το κλείνεις, τα κουτιά σου μένουν.",
      td: "Αυτοματισμοί αρχείων", tdHint: "Μικρές δουλειές που κρατούν τους φακέλους σου τακτοποιημένους, κάθε 10 λεπτά όσο είσαι συνδεδεμένος. Όλες είναι κλειστές μέχρι να ανοίξεις κάποια. Δεν σβήνουν και δεν αντικαθιστούν ποτέ αρχείο: ένα όνομα που υπάρχει γίνεται «όνομα (2)». Αρχεία που ακόμη κατεβαίνουν ή άλλαξαν τα τελευταία 3 λεπτά περιμένουν, και κάθε φορά μετακινούνται έως 40 αρχεία.",
      td_downloads: "Ταξινόμηση Λήψεων", td_downloadsHint: "Τα νέα αρχεία στις Λήψεις μπαίνουν σε φάκελο του είδους τους μέσα στις Λήψεις (Έγγραφα, Εικόνες, Ήχος, Βίντεο, Συμπιεσμένα, Προγράμματα, Άλλα).",
      td_desktop: "Ταξινόμηση Επιφάνειας εργασίας", td_desktopHint: "Το ίδιο για τα αρχεία της Επιφάνειας εργασίας.",
      td_receipts: "Τιμολόγια και αποδείξεις", td_receiptsHint: "Ένα PDF στις Λήψεις που το όνομά του έχει μία από αυτές τις λέξεις πηγαίνει στα Έγγραφα \u203a Τιμολόγια \u203a έτος-μήνας.", tdWords: "Λέξεις, χωρισμένες με κόμμα",
      td_archive: "Αρχειοθέτηση παλιών λήψεων", td_archiveHint: "Αρχεία στους φακέλους ειδών των Λήψεων που δεν άλλαξαν τόσες μέρες πηγαίνουν στις Λήψεις \u203a Αρχείο \u203a έτος.", tdDays: "Μέρες",
      td_checksum: "Έλεγχος λήψεων", td_checksumHint: "Ένα αρχείο με αρχείο .sha256 δίπλα του ελέγχεται μία φορά· η απάντηση φαίνεται στη λίστα παρακάτω.",
      td_screenshots: "Στιγμιότυπα ανά μήνα", td_screenshotsHint: "Τα στιγμιότυπα οθόνης μπαίνουν σε φάκελο ανά μήνα μέσα στις Εικόνες \u203a Screenshots.",
      td_renders: "Αντιγραφή νέων εξαγωγών", td_rendersHint: "Τα νέα αρχεία ήχου στον φάκελο που ορίζεις αντιγράφονται (δεν μετακινούνται) στη Μουσική \u203a Εξαγωγές, ώστε να τα βλέπουν το orOS Drive και το Studio.", tdFrom: "Φάκελος στον προσωπικό σου φάκελο, π.χ. REAPER Media",
      tdSave: "Αποθήκευση", tdSaved: "Αποθηκεύτηκε.", tdNow: "Εκτέλεση τώρα", tdNoFolder: "Αυτός ο φάκελος δεν είναι στον προσωπικό σου φάκελο.", tdLog: "Τελευταίες εκτελέσεις", tdNone: "Δεν έχει μετακινηθεί τίποτα ακόμη.",
      bk: "Αντίγραφο ασφαλείας", bkHint: "Αντιγράφει τον προσωπικό σου φάκελο (τα δεδομένα του orOS, τις ρυθμίσεις των εφαρμογών, τους φακέλους σου) σε έναν δίσκο που συνδέεις. Οι προσωρινές μνήμες, τα παιχνίδια του Steam και οι εφαρμογές του καταλόγου δεν αντιγράφονται: επιστρέφουν μόνα τους. Για νέο stick με όλα, κάνε Εγκατάσταση με δίσκο το νέο stick και τσέκαρε «Αντιγραφή των δεδομένων μου του orOS από αυτό το stick».",
      bkNoDisk: "Σύνδεσε έναν δίσκο ή stick και άνοιξέ τον στα Αρχεία για να κρατήσεις αντίγραφο εκεί.", bkTo: "Αντίγραφο στο {d}", bkRunning: "Αντίγραφο ασφαλείας… {p}%",
      bkDone: "Το αντίγραφο ασφαλείας έγινε.", bkNoRoom: "Δεν υπάρχει αρκετός ελεύθερος χώρος σε αυτόν τον δίσκο.", bkRestore: "Επαναφορά", bkOld: "Αντίγραφα που βρέθηκαν",
      bkItem: "{d} · {u} · {s}", bkAsk: "Να γίνει επαναφορά αυτού του αντιγράφου; Τα αρχεία του αντικαθιστούν όσα έχουν το ίδιο όνομα στον προσωπικό σου φάκελο όταν το orOS ξεκινήσει ξανά· όσα δεν έχει μένουν. Συνέχεια;",
      bkUnpack: "Προετοιμασία του αντιγράφου… {p}%", bkReady: "Έτοιμο. Το orOS ξεκινά ξανά για να μπουν τα αρχεία στη θέση τους.",
      wm: "Από τα Windows", wmHint: "Αντιγράφει τα Έγγραφα, τις Εικόνες, τη Μουσική, τα Βίντεο, τις Λήψεις και την Επιφάνεια εργασίας από έναν δίσκο Windows που άνοιξες στα Αρχεία στους ίδιους φακέλους εδώ. Στα Windows δεν αλλάζει τίποτα και εδώ δεν αντικαθίσταται τίποτα: ένα αρχείο με το ίδιο όνομα μπαίνει δίπλα ως «όνομα (Windows)».",
      wmItem: "{u} στο {d}", wmCopy: "Αντιγραφή", wmRunning: "Αντιγραφή από τα Windows… {p}%", wmDone: "Αντιγράφηκαν {c} αρχεία από τα Windows.", wmSkipped: "{s} δεν διαβάστηκαν (για παράδειγμα αρχεία που υπάρχουν μόνο στο OneDrive).",
      printNone: "Δεν υπάρχουν ακόμη εκτυπωτές. Όσοι υποστηρίζουν AirPrint ή IPP Everywhere εμφανίζονται μόνοι τους όταν είναι στο ίδιο δίκτυο ή συνδεθούν με USB. Για κάθε άλλον εκτυπωτή, πάτησε Εύρεση εκτυπωτών.",
      printFind: "Εύρεση εκτυπωτών", printFinding: "Αναζήτηση εκτυπωτών σε USB και στο δίκτυο…",
      printFoundNone: "Δεν βρέθηκαν άλλοι εκτυπωτές. Έλεγξε ότι ο εκτυπωτής είναι αναμμένος και συνδεδεμένος ή στο ίδιο δίκτυο, ή πρόσθεσέ τον με τη διεύθυνσή του.",
      printAdd: "Προσθήκη", printAdding: "Προσθήκη του {p}…", printAdded: "Ο {p} προστέθηκε. Τύπωσε μια δοκιμαστική σελίδα για έλεγχο.",
      printNoDriver: "Το orOS δεν έχει οδηγό για αυτόν τον εκτυπωτή", printUsb: "USB", printNet: "Δίκτυο",
      printAddr: "Διεύθυνση εκτυπωτή, π.χ. 192.168.1.20", printAddrBtn: "Προσθήκη με διεύθυνση",
      printRemove: "Αφαίρεση", printRemoveAsk: "Να αφαιρεθεί ο εκτυπωτής {p};",
      printHint: "Εκτύπωση από κάθε εφαρμογή με Ctrl+P.",
      qsReboot: "Επανεκκίνηση του υπολογιστή", qsMore: "Εκτυπωτές, δίσκοι, ενημέρωση…", volume: "Ένταση",
      gt: "Εργαλεία παιχνιδιών", gtHint: "Το MangoHud δείχνει καρέ ανά δευτερόλεπτο, θερμοκρασίες και φόρτο πάνω από ένα παιχνίδι· το gamescope τρέχει ένα παιχνίδι σε μικρότερη ανάλυση μεγεθυσμένο, με όριο καρέ (στο Steam: Ιδιότητες › Επιλογές εκκίνησης «gamescope -f -- %command%»).", gtInstall: "Εγκατάσταση MangoHud και gamescope", gtRunning: "Εγκατάσταση εργαλείων παιχνιδιών… {p}%", gtReady: "Το MangoHud και το gamescope είναι εγκατεστημένα.", gtOverlay: "Ένδειξη σε κάθε παιχνίδι",
      gamesLib: "Βιβλιοθήκη παιχνιδιών σε άλλο δίσκο", gamesLibHint: "Τα παιχνίδια πιάνουν πολύ χώρο. Διάλεξε δίσκο με μορφή Linux (ext4, btrfs ή xfs), 16 GB και πάνω: το orOS τον ανοίγει σε κάθε εκκίνηση.",
      gamesLibOn: "Τα παιχνίδια πάνε στον δίσκο {d}, φάκελος {p}. Στο Steam πρόσθεσέ τον μία φορά από Settings › Storage › Add drive· στο Heroic ή στο Lutris διάλεξέ τον ως φάκελο εγκατάστασης.",
      gamesLibAway: "Ο δίσκος παιχνιδιών {d} δεν είναι συνδεδεμένος.", gamesLibUse: "Χρήση για παιχνίδια", gamesLibOff: "Να μη χρησιμοποιείται για παιχνίδια",
      gamesLibHere: "Τα παιχνίδια μπαίνουν στον δίσκο του orOS, που έχει {f} GB ελεύθερα. Δεν χρειάζεται να κάνεις κάτι, εκτός αν θέλεις περισσότερο χώρο.", gamesLibHereNoFree: "Τα παιχνίδια μπαίνουν στον δίσκο του orOS. Δεν χρειάζεται να κάνεις κάτι, εκτός αν θέλεις περισσότερο χώρο.",
      gamesLibNone: "Για περισσότερο χώρο, σύνδεσε δεύτερο δίσκο με μορφή Linux (ext4, btrfs ή xfs), 16 GB και πάνω. Οι δίσκοι με μορφή Windows (NTFS, exFAT) δεν κρατούν σωστά τα παιχνίδια των Windows.",
      gamesLibAsk: "Να χρησιμοποιηθεί ο δίσκος {d} για παιχνίδια; Τίποτα δεν σβήνεται· το orOS προσθέτει έναν φάκελο Games.",
      sc: "Κέντρο λογισμικού", scOpen: "Κέντρο λογισμικού", scLine: "Προγράμματα, παιχνίδια, οδηγοί και εργαλεία πέρα από τις εφαρμογές του orOS.", scClose: "Κλείσιμο",
      scShelves: "Κατηγορίες", scHome: "Αρχική", scInstalled: "Εγκατεστημένα", scNoneInstalled: "Δεν έχει εγκατασταθεί τίποτα ακόμη.", scAll: "Όλα τα προγράμματα",
      scHint: "Μόνο προγράμματα που δοκιμάσαμε στο orOS. Για τις περισσότερες δουλειές προηγούνται οι εφαρμογές του orOS: η κάρτα λέει πότε κάποια από αυτές κάνει το ίδιο.",
      scShelf_games: "Παιχνίδια", scAbout_games: "Καταστήματα παιχνιδιών, παιχνίδια των Windows και τα εργαλεία τους.",
      scShelf_sound: "Ήχος και μουσική", scAbout_sound: "Το REAPER και τα plugins σας των Windows.",
      scShelf_ai: "Τεχνητή νοημοσύνη", scAbout_ai: "Ανοιχτά μοντέλα σε αυτόν τον υπολογιστή και η εφαρμογή Claude.",
      scShelf_privacy: "Ιδιωτικότητα και internet", scAbout_privacy: "Tor Browser, πρόσθετα για το παράθυρο Internet και Proton Mail Bridge.",
      scShelf_drivers: "Κάρτα γραφικών και οδηγοί", scAbout_drivers: "Η κάρτα γραφικών σας και ο οδηγός της ίδιας της NVIDIA.",
      scShelf_dev: "Προγραμματιστές", scAbout_dev: "Τερματικό και κουτιά Linux για να γράφεις κώδικα.",
      scShelf_languages: "Γλώσσες", scAbout_languages: "Ορθογράφος, πληκτρολόγια, φωνές και άλλα για τις γλώσσες που γράφεις, κρατημένα σε αυτόν τον δίσκο.",
      langsTitle: "Γλώσσες για τα κείμενά σου", langsHint: "Τις διαλέγεις στις Ρυθμίσεις του orOS › Γλώσσα και αναζήτηση. Ό,τι προσθέσεις μένει σε αυτόν τον δίσκο και δουλεύει χωρίς internet· ο περιηγητής ελέγχει την ορθογραφία τους από την επόμενη εκκίνησή του.",
      langsOpen: "Άνοιγμα των Γλωσσών στις Ρυθμίσεις", langsHave: "Λεξικά του περιηγητή σε αυτόν τον δίσκο: {a}.", langsNone: "Δεν έχουν προστεθεί λεξικά του περιηγητή ακόμη: τα ελληνικά και τα αγγλικά υπάρχουν πάντα.",
      scInOros: "Στο orOS: {a}", scFirst: "Δοκίμασε πρώτα του orOS", scFirstHint: "Αυτές οι εφαρμογές του orOS κάνουν την ίδια δουλειά, χωρίς εγκατάσταση.", scOpenOros: "Άνοιγμα: {a}",
      scInstalledTag: "Εγκατεστημένο", scSize: "{s} GB", scTorOpen: "Άνοιγμα του Tor Browser",
      scShelf_tools: "Εργαλεία", scAbout_tools: "Προγράμματα που χρησιμοποιούν οι εφαρμογές του orOS σε αυτόν τον υπολογιστή για τις βαριές δουλειές: PDF, εικόνες, βίντεο, έγγραφα, 3D.",
      toolsHint: "Οι εφαρμογές του orOS τα καλούν μόνες τους όταν υπάρχουν (μέσω του orOS Bridge, μόνο συγκεκριμένες δουλειές, ποτέ άλλες εντολές). Χωρίς αυτά οι εφαρμογές δουλεύουν στον browser.",
      toolUsedIn: "Χρησιμοποιείται σε: {a}", toolExtra: "Ολόκληρο πρόγραμμα: το ανοίγεις μόνος σου, όπως κάθε πρόγραμμα σε αυτόν τον υπολογιστή.", toolBuiltIn: "Μέρος του orOS USB", toolGuide: "Οδηγός", toolInstall: "Εγκατάσταση", toolRemove: "Αφαίρεση",
      toolAsk: "Εγκατάσταση του {n} ({s} GB) στον προσωπικό σας φάκελο;", toolRemoveAsk: "Αφαίρεση του {n}; Οι εφαρμογές του orOS θα κάνουν ξανά αυτή τη δουλειά στον browser.",
      toolOutdated: "Μια νεότερη έκδοση ήρθε με αυτό το σύστημα.", toolUpdate: "Ενημέρωση",
      soft: "Λογισμικό", softHint: "Προγράμματα που δοκιμάσαμε στο orOS. Εγκαθίστανται σε αυτό το stick, μένουν μετά από επανεκκίνηση και ενημερώνονται μόνα τους.",
      console: "Λειτουργία κονσόλας", consoleHint: "Το Big Picture του Steam μόνο του στην οθόνη, για την τηλεόραση και χειριστήριο. Για επιστροφή στο orOS: Power › Exit Steam.",
      consoleStart: "Έναρξη λειτουργίας κονσόλας", consoleBoot: "Ο υπολογιστής ξεκινά σε λειτουργία κονσόλας", consoleNoSteam: "Εγκατάστησε πρώτα το Steam: η λειτουργία κονσόλας είναι το Big Picture του Steam.",
      softGames: "Παιχνίδια και καταστήματα παιχνιδιών", softApps: "Προγράμματα",
      softBridgeHint: "Άνοιξέ το μία φορά και συνδέσου στην Proton. Μετά πρόσθεσε τη διεύθυνση Proton στο orOS Mail με τον κωδικό που δείχνει το Bridge (Mailbox details). Το Bridge ξεκινά μόνο του με το orOS.",
      softAddons: "Πρόσθετα για το παράθυρο Internet",
      aimgSection: "Προγράμματα που κατέβασες (AppImage)", aimgHint: "Τα προγράμματα AppImage στις Λήψεις ή στην Επιφάνεια εργασίας ανοίγουν από εδώ με ένα κλικ.", aimgNone: "Δεν υπάρχει AppImage στις Λήψεις ή στην Επιφάνεια εργασίας.", aimgAsk: "Να ανοίξει το {n}; Είναι πρόγραμμα από το internet: άνοιξέ το μόνο αν εμπιστεύεσαι την πηγή του.",
      softInstall: "Εγκατάσταση", softOpen: "Άνοιγμα", softRemove: "Αφαίρεση: {n}", softUpdate: "Ενημέρωση όλων τώρα",
      softGetting: "Εγκατάσταση {n}… {p}%", softRemoving: "Αφαίρεση {n}…", softUpdating: "Ενημέρωση… {p}%",
      softAsk: "Το {n} κατεβαίνει από το Flathub (περίπου {s} GB μαζί με ό,τι χρειάζεται) και εγκαθίσταται σε αυτό το stick. Συνέχεια;",
      softRemoveAsk: "Να αφαιρεθεί το {n}; Οι ρυθμίσεις του και τα αποθηκευμένα παιχνίδια στον φάκελο χρήστη μένουν.",
      softError: "Δεν έγινε: {e}", softNoSpace: "Δεν φτάνει ο ελεύθερος χώρος: χρειάζονται περίπου {s} GB.",
      softFree: "Ελεύθερα είναι {f} GB.", softSizing: "Έλεγχος του πραγματικού μεγέθους…",
      scEnOnly: "Μόνο στα αγγλικά", scEnOnlyAsk: "Τα μενού του είναι μόνο στα αγγλικά: δεν υπάρχει ακόμη ελληνική μετάφραση.",
      softNoPersist: "Τα προγράμματα χρειάζονται stick με persistence (ή orOS εγκατεστημένο στον υπολογιστή): χωρίς αυτό θα χάνονταν στο κλείσιμο.",
      softOwner: "Μόνο ο κάτοχος του stick προσθέτει ή αφαιρεί προγράμματα και πρόσθετα.",
      softAddonOn: "Ενεργό", softAddonHint: "Το πρόσθετο εγκαθίσταται στο παράθυρο Internet σε λίγα δευτερόλεπτα και ενημερώνεται μόνο του· απενεργοποίησέ το για να αφαιρεθεί.", softAddonWaiting: "Δεν είναι ακόμα στο παράθυρο Διαδικτύου. Αν λείπει και μετά από επανεκκίνηση του orOS, στείλε αναφορά προβλήματος.",
      softMore: "Περισσότερες επιλογές", softFree: "Ελεύθερος χώρος: {f} GB",
      proton: "GE-Proton", protonHint: "Το Proton με επιπλέον διορθώσεις για παιχνίδια, συχνά αυτό που χρειάζεται ένα παιχνίδι σε κάρτα NVIDIA. Στο Steam το διαλέγεις μία φορά ανά παιχνίδι: Properties › Compatibility › GE-Proton (orOS)· από εκεί και πέρα το παιχνίδι τρέχει πάντα το νεότερο.",
      protonHave: "Εγκατεστημένο: {v}", protonNone: "Δεν έχει εγκατασταθεί ακόμη.", protonUpdate: "Ενημέρωση GE-Proton", protonInstall: "Εγκατάσταση GE-Proton",
      protonAsk: "Το νεότερο GE-Proton (περίπου 500 MB, περίπου 1,5 GB μετά την αποσυμπίεση) κατεβαίνει από το GitHub (GloriousEggroll/proton-ge-custom) και ελέγχεται. Συνέχεια;",
      protonGetting: "Λήψη GE-Proton… {p}%", protonDone: "Το GE-Proton είναι ενημερωμένο. Αν το Steam είναι ανοιχτό, κλείσ' το και άνοιξέ το ξανά για να δει τη νέα έκδοση.",
      protonAuto: "Αυτόματη λήψη νέων εκδόσεων GE-Proton", protonAutoHint: "Μία φορά τη μέρα, όταν ξεκινά το orOS, μόνο όταν βγει νέα έκδοση.",
      protonRemove: "Αφαίρεση GE-Proton (orOS)", protonRemoveAsk: "Να αφαιρεθεί το GE-Proton (orOS); Τα παιχνίδια που το χρησιμοποιούν γυρίζουν στο Proton του Steam. Οι εκδόσεις του ProtonPlus μένουν.",
      protonNoSteam: "Το Steam δεν είναι εγκατεστημένο.",
      wpSection: "Windows plugins (VST)", wpHint: "Plugins VST3 και CLAP των Windows στο orOS Studio και στο REAPER (VST2 στο REAPER), μέσω Wine και yabridge. Plugins με iLok ή online ενεργοποίηση συνήθως δεν δουλεύουν.",
      wpInstall: "Ρύθμιση ({s} MB)", wpGetting: "Ρύθμιση των Windows plugins… {p}%", wpVersion: "{v}",
      wpFiles: "Εγκαταστάτες και plugins στις Λήψεις", wpNoFiles: "Κατέβασε στις Λήψεις τον εγκαταστάτη Windows ενός plugin (.exe, .msi), ένα .zip ή ένα αρχείο .vst3/.clap/.dll· θα εμφανιστεί εδώ.",
      wpAdd: "Εγκατάσταση", wpAdding: "Εγκατάσταση… μπορεί να ανοίξει το παράθυρο του εγκαταστάτη πάνω από το orOS.", wpDone: "Έτοιμο. Στο Studio πάτα Αναζήτηση plugins.",
      wpPlugins: "Windows plugins: {n}", wpNone: "Δεν υπάρχουν ακόμα Windows plugins.", wpRemove: "Αφαίρεση των Windows plugins",
      wpRemoveAsk: "Να αφαιρεθούν το Wine, το yabridge και όλα τα Windows plugins που εγκαταστάθηκαν εδώ;", wpNoPersist: "Χρειάζεται stick με χώρο αποθήκευσης (persistence).",
      rpHint: "Το REAPER της Cockos για Linux, από το reaper.fm, με τα NULL JSFX στα Effects του. Βλέπει τα ίδια plugins με το Studio, και τα Windows plugins. Ήχος: στο REAPER, Preferences › Audio › Device, διάλεξε JACK ή ALSA· και τα δύο περνούν από το PipeWire, οπότε το Low latency ορίζει και το δικό του buffer. Το REAPER είναι πρόγραμμα της Cockos με δική του άδεια.",
      rpInstall: "Λήψη του REAPER ({s} MB)", rpGetting: "Λήψη του REAPER… {p}%", rpVersion: "REAPER {v} · NULL JSFX {n}",
      rpOpen: "Άνοιγμα του REAPER", rpUpdate: "Ενημέρωση REAPER και NULL JSFX", rpRemove: "Αφαίρεση του REAPER",
      rpRemoveAsk: "Να αφαιρεθεί το REAPER; Οι ρυθμίσεις, τα projects και τα NULL JSFX μένουν.",
      drShared: "Το orOS Drive εδώ λέγεται «oros», όπως όλα τα stick του orOS ως τώρα, οπότε οι φάκελοί τους ανακατεύονται στο orOS › Drive/oros. Το δικό του όνομα αυτού του stick είναι «{n}».",
      drRename: "Χρήση του «{n}»", drRenameAsk: "Να μετονομαστεί το orOS Drive εδώ σε «{n}»; Οι φάκελοί του θα συγχρονίζονται στο orOS › Drive/{n} (ο πρώτος συγχρονισμός μόνο προσθέτει). Τίποτα δεν διαγράφεται: ο παλιός φάκελος Drive/oros μένει στο orOS για να τον τακτοποιήσεις.",
      drRenamed: "Το orOS Drive λέγεται πλέον «{n}».",
      drHint: "Το orOS Vault σου σε αυτό το stick: φάκελοι σε συγχρονισμό και όλος ο δίσκος του orOS ως φάκελος ~/orOS (Ρυθμίσεις › Ο δίσκος του orOS ως φάκελος), ώστε το REAPER να ανοίγει και να αποθηκεύει projects εκεί, π.χ. στο Μουσική/Projects. Συνδέσου με το Dropbox που συγχρονίζει το orOS και ξεκλείδωσε με τη φράση συγχρονισμού.",
      drSetUp: "Ρύθμιση του orOS Drive", drOpen: "Ρυθμίσεις του orOS Drive", drRunning: "Το orOS Drive {v} τρέχει.", drStopped: "Το orOS Drive {v} είναι ρυθμισμένο και ξεκινά με το orOS.",
      drDisk: "Ο δίσκος του orOS: {p}",
      lowLat: "Χαμηλή καθυστέρηση (Studio)", lowLatBuf: "Buffer", lowLatMs: "{n} δείγματα · {ms} ms",
      lowLatHint: "Για ηχογράφηση και ζωντανό παίξιμο μέσα από το orOS Studio, το orOS Bridge ή το REAPER: μικρό buffer ήχου για όλα τα προγράμματα και ο επεξεργαστής στο φουλ. Καταναλώνει περισσότερη μπαταρία.",
      lowLatRestart: "Το υπόλοιπο (η χαμηλή καθυστέρηση του πυρήνα) ισχύει από την επόμενη εκκίνηση.", lowLatRestartNow: "Επανεκκίνηση τώρα",
      lowLatKernel: "Ο πυρήνας τρέχει σε χαμηλή καθυστέρηση.",
      gpu: "Κάρτα γραφικών", gpuCards: "{n}", gpuOffload: "Παιχνίδια στη δυνατή κάρτα γραφικών",
      gpuOffloadHint: "Σε laptop με δύο κάρτες, τα παιχνίδια χρησιμοποιούν τη δυνατότερη και το orOS αυτή που εξοικονομεί μπαταρία.",
      nvInstall: "Εγκατάσταση οδηγού NVIDIA ({s} MB)", nvHint: "Ο οδηγός της ίδιας της NVIDIA δίνει στα παιχνίδια πλήρη ταχύτητα. Χωρίς αυτόν χρησιμοποιείται ο ανοιχτός οδηγός nouveau.",
      nvAsk: "Ο οδηγός NVIDIA ({s} MB) κατεβαίνει από την επίσημη έκδοση του orOS, ελέγχεται και χρησιμοποιείται από την επόμενη εκκίνηση. Συνέχεια;",
      nvAskSB: "Ο οδηγός NVIDIA ({s} MB) κατεβαίνει από την επίσημη έκδοση του orOS και ελέγχεται. Επειδή το Secure Boot είναι ενεργό, ο υπολογιστής πρέπει να εμπιστευτεί μία φορά το κλειδί του orOS: στην επόμενη εκκίνηση μια μπλε οθόνη ζητά έναν κωδικό που σου δείχνει εδώ το orOS. Συνέχεια;",
      nvGetting: "Λήψη του οδηγού NVIDIA… {p}%", nvOn: "Χρησιμοποιείται ο οδηγός NVIDIA {v}.",
      nvRestart: "Ο οδηγός NVIDIA εγκαταστάθηκε. Χρησιμοποιείται από την επόμενη εκκίνηση.",
      nvMok: "Ένα βήμα ακόμα στην επόμενη εκκίνηση: εμφανίζεται μια μπλε οθόνη. Διάλεξε Enroll MOK › Continue › Yes, πληκτρολόγησε αυτόν τον κωδικό και μετά διάλεξε Reboot.",
      nvMokCode: "Κωδικός: {c}", nvRestartNow: "Επανεκκίνηση τώρα",
      nvNotLoaded: "Ο οδηγός NVIDIA είναι εγκατεστημένος, αλλά χρησιμοποιείται ο ανοιχτός οδηγός: {w}",
      nvHung: "Μια εκκίνηση με τον οδηγό NVIDIA σταμάτησε όσο φόρτωνε ο οδηγός, γι' αυτό το orOS τον αφαίρεσε και ο υπολογιστής δουλεύει χωρίς αυτόν. Μπορείς να τον εγκαταστήσεις ξανά για να δοκιμάσεις άλλη μία φορά.",
      nvOld: "Αυτή η κάρτα NVIDIA (Kepler: GeForce 600 και 700) χρειάζεται τον οδηγό 470 της NVIDIA, που δεν μπορεί να σχεδιάσει την επιφάνεια του orOS (του λείπει το GBM που χρειάζεται το Wayland· η NVIDIA το πρόσθεσε στον 495). Δουλεύει με τον ανοιχτό οδηγό nouveau: καλός για την επιφάνεια, τα βίντεο και παλαιότερα παιχνίδια.",
      nvRemove: "Αφαίρεση του οδηγού NVIDIA", nvRemoveAsk: "Να αφαιρεθεί ο οδηγός NVIDIA; Από την επόμενη εκκίνηση χρησιμοποιείται ο ανοιχτός οδηγός.",
      nvNoPersist: "Ο οδηγός NVIDIA χρειάζεται stick με persistence (ή orOS εγκατεστημένο στον υπολογιστή).",
      nvUpdate: "Ο οδηγός NVIDIA αυτού του συστήματος έρχεται με την επόμενη Ενημέρωση συστήματος, ή εγκατάστησέ τον ξανά εδώ.",
      ai: "Τοπικό AI", aiHint: "Δωρεάν AI για τον Βοηθό του orOS που τρέχει σε αυτόν τον υπολογιστή: δουλεύει χωρίς internet και ό,τι γράφεις δεν φεύγει ποτέ από τον υπολογιστή.",
      aiInstall: "Εγκατάσταση τοπικού AI (περίπου {s} GB)", aiGetting: "Ετοιμάζεται το τοπικό AI… {p}%",
      aiKeepUsing: "Μπορείς να συνεχίσεις να χρησιμοποιείς το orOS. Ο Βοηθός θα το χρησιμοποιήσει μόνος του μόλις είναι έτοιμο.",
      aiAsk: "Θα κατέβουν μία φορά περίπου {s} GB από τις επίσημες πηγές και θα ελεγχθούν. Σε αργή σύνδεση θα πάρει λίγη ώρα· μπορείς να συνεχίσεις να χρησιμοποιείς το orOS. Συνέχεια;",
      aiAskModel: "Θα κατέβουν περίπου {s} GB και θα ελεγχθούν. Συνέχεια;",
      aiReady: "Έτοιμο. Ο Βοηθός το χρησιμοποιεί μόνος του. Είναι πιο αργό από το online AI, ειδικά σε παλιότερους υπολογιστές.",
      aiMore: "Περισσότερες επιλογές", aiNeedsMem: "θέλει {g} GB μνήμης", aiModel: "Μοντέλο", aiRec: "προτείνεται", aiSizes: "Πολύ μικρό,Μικρό,Μεσαίο,Μεγάλο",
      aiModelHint: "Τα μεγαλύτερα μοντέλα απαντούν καλύτερα, αλλά πιο αργά, και θέλουν περισσότερη μνήμη.",
      aiAdd: "Λήψη αυτού του μοντέλου", aiNoModel: "Δεν υπάρχει ακόμη μοντέλο.", aiModels: "Σε αυτόν τον υπολογιστή: {m}",
      aiGPU: "Χρήση της κάρτας γραφικών", aiGPUHint: "Πιο γρήγορο με κάρτα που υποστηρίζεται. Κλείσ' το αν οι απαντήσεις αποτυγχάνουν ή η οθόνη κάνει περίεργα.",
      aiNoPersist: "Το τοπικό AI χρειάζεται stick με persistence partition (ή orOS εγκατεστημένο στον υπολογιστή): χωρίς αυτό θα γέμιζε τη μνήμη και θα χανόταν στο κλείσιμο.",
      aiOwner: "Μόνο ο κάτοχος μπορεί να εγκαταστήσει ή να αφαιρέσει το τοπικό AI.",
      aiError: "Το τοπικό AI δεν μπόρεσε να εγκατασταθεί: {e}", aiFree: "{f} GB ελεύθερα σε αυτόν τον δίσκο.",
      aiStopped: "Το τοπικό AI δεν τρέχει.", aiStartBtn: "Εκκίνηση",
      aiForget: "Αφαίρεση του {m}", aiForgetAsk: "Να αφαιρεθεί το μοντέλο {m};", aiRemove: "Αφαίρεση του τοπικού AI",
      aiRemoveAsk: "Να αφαιρεθεί το τοπικό AI με όλα τα μοντέλα του;", aiRemoved: "Το τοπικό AI αφαιρέθηκε.",
    },
  };
  Object.assign(TEXT.en, {
    exit: "Exit orOS", sleep: "Sleep", winFull: "Full screen", winWindow: "Show in a window",
    pcRestart: "Restart the computer", pcShutdown: "Shut down the computer", pcSleep: "Put the computer to sleep",
    sure: "{a}? Click again to confirm.", appUpdate: "orOS update",
    lockSure: "Tap again: {a}",
    appUpdateAvail: "A newer orOS is ready to download ({v}). It opens the next time you start orOS.",
    appUpdating: "Downloading orOS… {mb} MB", appUpdated: "Done. Close orOS and start it again to use the new version.",
    appUpdateNone: "This is the newest orOS ({v}).",
    reportSavedPc: "Saved in this computer's Downloads folder: {f}.", qsMorePc: "Update, problem report…",
    btSettings: "Bluetooth settings of this computer", btSettingsSub: "Opens the computer's settings",
    power: "Power", screenOff: "Turn the screen off after", sleepAfter: "Sleep after", never: "Never",
    minutes: "{n} min", hours: "{n} h", powerHint: "Closing the lid also puts the computer to sleep. A playing video keeps the screen on.",
    keyboard: "Keyboard", kbHint: "Choose up to 4 layouts; the first is used at the start.",
    kbV_intl: "international, dead keys", kbV_dvorak: "Dvorak", kbV_colemak: "Colemak", kbV_polytonic: "polytonic",
    kbV_simple: "simple", kbV_nodeadkeys: "no dead keys", kbV_neo: "Neo 2", kbV_extd: "extended (WinKeys)",
    kbV_oss: "alternative", kbV_bepo: "BÉPO", kbV_deadtilde: "dead tilde", kbV_fr: "French", kbV_f: "F", kbV_phonetic: "phonetic",
    kbSwitch: "Switch layout with", kbSw_alt_shift: "Alt+Shift", kbSw_win_space: "Super+Space", kbSw_ctrl_shift: "Ctrl+Shift", kbSw_caps: "Caps Lock",
    kbApply: "Apply (orOS starts again)", kbApplyAsk: "orOS starts again to use the new keyboard. Your work is kept. Continue?",
    kbPending: "Saved. It is used the next time orOS starts.", kbMax: "At most 4 layouts.",
    a11y: "Accessibility", reader: "Screen reader (Orca)",
    readerHint: "Reads the screen aloud with voices on this computer. Turn it on or off with Ctrl+Alt+Shift+J.",
    readerAsk: "orOS starts again once so the screen reader can read it. Continue?",
    readerOn: "Screen reader on. orOS starts again…", readerOff: "Screen reader off.",
    readerNone: "This system has no screen reader yet: use System update.",
    screens: "Screens", dispMode: "With two screens", disp_extend: "Extend", disp_duplicate: "Duplicate",
    disp_external: "Only the other screen", disp_internal: "Only this screen", dispBuiltIn: "Built-in screen",
    dispRes: "Resolution", dispScale: "Size", dispHint: "Ctrl+Alt+Shift+D switches between these.", dispNow: "Screens: {m}",
    dispOne: "One screen. Plug in another to duplicate or extend.",
    shotSaved: "Screenshot saved in Pictures › Screenshots", shotOpen: "Open", shotFail: "No screenshot: {e}",
    winShow: "Show {n}", winMin: "minimized", winBar: "Open windows", trayBar: "Programs in the background", trayMenu: "Menu of {n}",
  });
  Object.assign(TEXT.el, {
    bridgeCode: "Κωδικός σύζευξης του orOS Bridge: πληκτρολόγησέ τον στο orOS Studio",
    exit: "Έξοδος από το orOS", sleep: "Αναστολή", winFull: "Πλήρης οθόνη", winWindow: "Εμφάνιση σε παράθυρο",
    pcRestart: "Επανεκκίνηση του υπολογιστή", pcShutdown: "Τερματισμός του υπολογιστή", pcSleep: "Αναστολή του υπολογιστή",
    sure: "{a}; Πάτα ξανά για επιβεβαίωση.", appUpdate: "Ενημέρωση του orOS",
    lockSure: "Πάτα ξανά: {a}",
    appUpdateAvail: "Υπάρχει νεότερο orOS για λήψη ({v}). Ανοίγει την επόμενη φορά που θα ξεκινήσεις το orOS.",
    appUpdating: "Λήψη του orOS… {mb} MB", appUpdated: "Έτοιμο. Κλείσε το orOS και άνοιξέ το ξανά για τη νέα έκδοση.",
    appUpdateNone: "Έχεις το νεότερο orOS ({v}).",
    reportSavedPc: "Αποθηκεύτηκε στις Λήψεις αυτού του υπολογιστή: {f}.", qsMorePc: "Ενημέρωση, αναφορά προβλήματος…",
    btSettings: "Ρυθμίσεις Bluetooth του υπολογιστή", btSettingsSub: "Ανοίγει τις ρυθμίσεις του υπολογιστή",
    power: "Ενέργεια", screenOff: "Σβήσιμο οθόνης μετά από", sleepAfter: "Αναστολή μετά από", never: "Ποτέ",
    minutes: "{n} λεπτά", hours: "{n} ώρες", powerHint: "Και το κλείσιμο του καπακιού βάζει τον υπολογιστή σε αναστολή. Όσο παίζει βίντεο η οθόνη μένει αναμμένη.",
    keyboard: "Πληκτρολόγιο", kbHint: "Διάλεξε έως 4 διατάξεις· η πρώτη ισχύει στην εκκίνηση.",
    kbV_intl: "διεθνές, με νεκρά πλήκτρα", kbV_dvorak: "Dvorak", kbV_colemak: "Colemak", kbV_polytonic: "πολυτονικό",
    kbV_simple: "απλό", kbV_nodeadkeys: "χωρίς νεκρά πλήκτρα", kbV_neo: "Neo 2", kbV_extd: "εκτεταμένο (WinKeys)",
    kbV_oss: "εναλλακτικό", kbV_bepo: "BÉPO", kbV_deadtilde: "νεκρή περισπωμένη", kbV_fr: "γαλλικό", kbV_f: "F", kbV_phonetic: "φωνητικό",
    kbSwitch: "Αλλαγή διάταξης με", kbSw_alt_shift: "Alt+Shift", kbSw_win_space: "Super+Space", kbSw_ctrl_shift: "Ctrl+Shift", kbSw_caps: "Caps Lock",
    kbApply: "Εφαρμογή (το orOS ξαναξεκινά)", kbApplyAsk: "Το orOS θα ξαναξεκινήσει για να χρησιμοποιήσει το νέο πληκτρολόγιο. Η δουλειά σου μένει. Συνέχεια;",
    kbPending: "Αποθηκεύτηκε. Ισχύει την επόμενη φορά που θα ξεκινήσει το orOS.", kbMax: "Το πολύ 4 διατάξεις.",
    a11y: "Προσβασιμότητα", reader: "Αναγνώστης οθόνης (Orca)",
    readerHint: "Διαβάζει την οθόνη φωναχτά με φωνές αυτού του υπολογιστή. Άνοιγμα ή κλείσιμο με Ctrl+Alt+Shift+J.",
    readerAsk: "Το orOS θα ξαναξεκινήσει μία φορά για να μπορεί να το διαβάσει ο αναγνώστης οθόνης. Συνέχεια;",
    readerOn: "Ο αναγνώστης οθόνης άνοιξε. Το orOS ξαναξεκινά…", readerOff: "Ο αναγνώστης οθόνης έκλεισε.",
    readerNone: "Αυτό το σύστημα δεν έχει ακόμη αναγνώστη οθόνης: κάνε Ενημέρωση συστήματος.",
    screens: "Οθόνες", dispMode: "Με δύο οθόνες", disp_extend: "Επέκταση", disp_duplicate: "Διπλασιασμός",
    disp_external: "Μόνο η άλλη οθόνη", disp_internal: "Μόνο αυτή η οθόνη", dispBuiltIn: "Ενσωματωμένη οθόνη",
    dispRes: "Ανάλυση", dispScale: "Μέγεθος", dispHint: "Με Ctrl+Alt+Shift+D αλλάζεις ανάμεσά τους.", dispNow: "Οθόνες: {m}",
    dispOne: "Μία οθόνη. Σύνδεσε άλλη για διπλασιασμό ή επέκταση.",
    shotSaved: "Το στιγμιότυπο αποθηκεύτηκε στις Εικόνες › Στιγμιότυπα", shotOpen: "Άνοιγμα", shotFail: "Δεν έγινε στιγμιότυπο: {e}",
    winShow: "Εμφάνιση: {n}", winMin: "ελαχιστοποιημένο", winBar: "Ανοιχτά παράθυρα", trayBar: "Προγράμματα στο παρασκήνιο", trayMenu: "Μενού: {n}",
  });
  const lang = () => ((localStorage.getItem("oros-lang") || navigator.language || "en").slice(0, 2) === "el" ? "el" : "en");
  const t = (k, v) => {
    let s = TEXT[lang()][k] || TEXT.en[k] || k;
    for (const [a, b] of Object.entries(v || {})) s = s.replace("{" + a + "}", () => String(b));
    return s;
  };

  // bg.js asks after the browser starts, and loads the page again when
  // nobody answers (see reloadBare there).
  // alive (WATCH-HIDDEN, laptop 2026-12-22): the page has painted once, or
  // is hidden (a tab behind another one, such as an add-on's first-run
  // page, never paints and Chromium slows its timers to once a minute), so
  // bg.js pings the watchdog for it. A window that never painted while in
  // view still sends nothing, and the watchdog still starts it again.
  let painted = false;
  chrome.runtime.onMessage.addListener((msg, sender, send) => {
    if (msg && msg.cmd === "oros-here") {
      const d = document.documentElement;
      send({ here: true, alive: painted || document.hidden,
        awake: d.getAttribute("data-oros-awake") === "1", job: d.getAttribute("data-oros-awake-job") === "1" });
    }
  });

  const call = (msg) => new Promise((resolve) => {
    try {
      chrome.runtime.sendMessage(msg, (res) => {
        const err = chrome.runtime.lastError;
        resolve(res || { ok: false, error: err ? err.message : "no answer" });
      });
    } catch (e) {
      resolve({ ok: false, error: String(e) });
    }
  });

  // orOS's Start page (startpage/, the Internet window's first page): only
  // its Tor button, and data-oros-sys-platform for its VPN guide link. The page shows "New Tor window" while
  // data-oros-sys-tor is "1" and fires "oros-sys-tor" on a press, which
  // runs the same Tor steps as the top-bar button (ask before the first
  // download, oros-system checks the signature). Nothing else of this
  // script runs there: no top-bar buttons and no watchdog ping, which
  // belongs to orOS's own window.
  if (location.pathname.startsWith("/startpage/")) {
    call({ cmd: "status" }).then((st) => {
      if (st.ok && (!st.caps || st.caps.tor)) document.documentElement.setAttribute("data-oros-sys-tor", "1");
      // Which guide its "VPN extension" link opens (oros-usb or oros-portable PRIVATE-BROWSING.md).
      if (st.ok) document.documentElement.setAttribute("data-oros-sys-platform", st.platform === "portable" ? "portable" : "usb");
    });
    let torBusy = false;
    document.addEventListener("oros-sys-tor", async () => {
      if (torBusy) return;
      torBusy = true;
      try {
        const st = await call({ cmd: "tor.status" });
        if (st.ok && st.running) return;             // already downloading
        if (st.ok && !st.installed) {
          let q = t("torAsk");
          if (st.persistent === false) q = t("torAskNoPersist") + "\n\n" + q;
          if (!confirm(q)) return;
        }
        const r = await call({ cmd: "tor.open" });
        if (!r.ok) alert(t("torError", { e: r.error }));
      } finally {
        torBusy = false;
      }
    });
    return;
  }

  const ICON = {
    wifi: '<svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M2 8.5a15 15 0 0 1 20 0"/><path d="M5 12a10.5 10.5 0 0 1 14 0"/><path d="M8.5 15.5a5.5 5.5 0 0 1 7 0"/><circle cx="12" cy="19" r="1" fill="currentColor"/></svg>',
    wifiOff: '<svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M2 8.5a15 15 0 0 1 20 0" opacity=".35"/><path d="M5 12a10.5 10.5 0 0 1 14 0" opacity=".35"/><path d="M8.5 15.5a5.5 5.5 0 0 1 7 0" opacity=".35"/><path d="M3 3l18 18"/></svg>',
    wired: '<svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><rect x="3" y="14" width="18" height="6" rx="1"/><path d="M7 14v-4h10v4M12 10V4"/></svg>',
    power: '<svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M12 3v9"/><path d="M6.3 7.3a8 8 0 1 0 11.4 0"/></svg>',
    onion: '<svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M12 3c-1 2-1 3 0 4"/><path d="M12 7c4 2 7 5 7 8.5A7 6.5 0 0 1 5 15.5C5 12 8 9 12 7z"/><path d="M12 10c2 1.5 3.5 3.3 3.5 5.5S14 19 12 19s-3.5-1.3-3.5-3.5S10 11.5 12 10z"/></svg>',
    globe: '<svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><circle cx="12" cy="12" r="9"/><path d="M3 12h18M12 3a14 14 0 0 1 0 18M12 3a14 14 0 0 0 0 18"/></svg>',
    eye: '<svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M2 12s3.5-7 10-7 10 7 10 7-3.5 7-10 7S2 12 2 12z"/><circle cx="12" cy="12" r="3"/></svg>',
    eyeOff: '<svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M2 12s3.5-7 10-7 10 7 10 7-3.5 7-10 7S2 12 2 12z"/><circle cx="12" cy="12" r="3"/><path d="M3 3l18 18"/></svg>',
    drive: '<svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><rect x="3" y="13" width="18" height="7" rx="2"/><path d="M5 13l2.5-8h9L19 13"/><circle cx="17" cy="16.5" r=".8" fill="currentColor"/></svg>',
    usb: '<svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><rect x="7" y="9" width="10" height="13" rx="2"/><path d="M9 9V3h6v6M11 5.5h0M13 5.5h0"/></svg>',
    folder: '<svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="2" stroke-linejoin="round"><path d="M3 6.5A1.5 1.5 0 0 1 4.5 5H9l2 2h8.5A1.5 1.5 0 0 1 21 8.5v9a1.5 1.5 0 0 1-1.5 1.5h-15A1.5 1.5 0 0 1 3 17.5z"/></svg>',
    speaker: '<svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M11 5L6 9H3v6h3l5 4z"/><path d="M15.5 8.5a5 5 0 0 1 0 7"/><path d="M18.5 5.5a9 9 0 0 1 0 13"/></svg>',
    speakerOff: '<svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M11 5L6 9H3v6h3l5 4z"/><path d="M22 9l-6 6M16 9l6 6"/></svg>',
    sun: '<svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><circle cx="12" cy="12" r="4"/><path d="M12 2v2M12 20v2M4.9 4.9l1.4 1.4M17.7 17.7l1.4 1.4M2 12h2M20 12h2M4.9 19.1l1.4-1.4M17.7 6.3l1.4-1.4"/></svg>',
    bt: '<svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M7 7l10 10-5 5V2l5 5L7 17"/></svg>',
    gear: '<svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><rect x="3" y="4" width="18" height="12" rx="2"/><path d="M8 20h8M12 16v4"/></svg>',
    chat: '<svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M4 5h16v11H9l-5 4z"/></svg>',
    win: '<svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="2" stroke-linejoin="round"><rect x="3" y="4" width="18" height="16" rx="2"/><path d="M3 9h18"/></svg>',
    more: '<svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M9 6l6 6-6 6"/></svg>',
    lock: '<svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2"><rect x="5" y="11" width="14" height="9" rx="2"/><path d="M8 11V8a4 4 0 0 1 8 0v3"/></svg>',
  };

  const CSS = `
    :host { all: initial; }
    .panel { position: fixed; top: 46px; right: 10px; width: 340px; max-height: calc(100vh - 60px); overflow: auto;
      background: #1f1d1a; color: #e8e4dc; border: 1px solid #3a352d; border-radius: 12px; padding: 14px;
      font: 14px/1.4 system-ui, "Noto Sans", sans-serif; box-shadow: 0 12px 40px rgba(0,0,0,.5); z-index: 2147483000; }
    h2 { font-size: 15px; margin: 0 0 10px; color: #d4af37; font-weight: 600; }
    h3 { font-size: 12px; text-transform: uppercase; letter-spacing: .06em; color: #a69d8e; margin: 14px 0 6px; font-weight: 600; }
    .row { display: flex; align-items: center; gap: 8px; }
    .grow { flex: 1; }
    .muted { color: #a69d8e; font-size: 13px; }
    button { font: inherit; color: #e8e4dc; background: #2c2924; border: 1px solid #3f3a32; border-radius: 8px; padding: 7px 10px; cursor: pointer; }
    button:hover { border-color: #d4af37; }
    button.primary { background: #d4af37; color: #1b1a18; border-color: #d4af37; font-weight: 600; }
    button.danger { background: #8c2f2f; border-color: #8c2f2f; color: #fff; font-weight: 600; }
    button:disabled { opacity: .45; cursor: default; }
    .net { display: flex; align-items: center; gap: 8px; width: 100%; text-align: left; margin: 3px 0; background: #26231f; }
    .net.on { border-color: #d4af37; }
    input[type=password], input[type=text] { font: inherit; width: 100%; box-sizing: border-box; background: #14120f; color: #e8e4dc;
      border: 1px solid #3f3a32; border-radius: 8px; padding: 7px 9px; margin: 6px 0; }
    .disk { display: flex; align-items: center; gap: 8px; margin: 4px 0; }
    .disk .name { flex: 1; min-width: 0; }
    .disk .name div { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
    .disk button { padding: 5px 10px; }
    .pw { display: flex; align-items: center; gap: 6px; }
    .pw button { padding: 6px 8px; line-height: 0; }
    input[type=range] { width: 100%; accent-color: #d4af37; }
    select { font: inherit; width: 100%; box-sizing: border-box; background: #14120f; color: #e8e4dc; border: 1px solid #3f3a32; border-radius: 8px; padding: 7px 8px; }
    .switch { position: relative; width: 40px; height: 22px; border-radius: 11px; background: #3f3a32; border: none; padding: 0; }
    .switch::after { content: ""; position: absolute; top: 3px; left: 3px; width: 16px; height: 16px; border-radius: 50%; background: #e8e4dc; transition: left .15s; }
    .switch.on { background: #d4af37; }
    .switch.on::after { left: 21px; }
    .bar { height: 8px; background: #2c2924; border-radius: 4px; overflow: hidden; margin: 8px 0; }
    .bar > div { height: 100%; background: #d4af37; width: 0; transition: width .4s; }
    label.chk { display: flex; gap: 8px; align-items: flex-start; margin: 8px 0; }
    .msg { margin: 6px 0; font-size: 13px; }
    .msg.err { color: #f0a0a0; }
    summary { cursor: pointer; font-size: 13px; color: #c9c1b3; padding: 4px 0; }
    .power { display: flex; gap: 8px; margin-top: 14px; }
    [hidden] { display: none !important; }
    .power button { flex: 1; }
    /* Software Center (SC-2): its own window over orOS. */
    .panel.center { top: 4vh; left: 50%; right: auto; transform: translateX(-50%); width: min(980px, calc(100vw - 16px));
      height: 92vh; max-height: 92vh; padding: 0; overflow: hidden; display: flex; flex-direction: column; box-sizing: border-box; }
    .c-head { display: flex; align-items: center; gap: 8px; padding: 12px 14px; border-bottom: 1px solid #3a352d; }
    .c-head h2 { flex: 1; margin: 0; font-size: 17px; }
    .c-body { display: flex; flex: 1; min-height: 0; }
    .c-nav { width: 210px; flex: none; overflow: auto; padding: 10px; border-right: 1px solid #3a352d; box-sizing: border-box; }
    .c-nav button { display: block; width: 100%; text-align: left; margin: 2px 0; background: none; border-color: transparent; }
    .c-nav button[aria-current=page] { background: #2c2924; border-color: #d4af37; }
    .c-main { flex: 1; min-width: 0; overflow: auto; padding: 14px 16px; }
    .c-title { font-size: 15px; text-transform: none; letter-spacing: 0; color: #d4af37; margin: 0 0 4px; }
    .cards, .tiles { display: grid; grid-template-columns: repeat(auto-fill, minmax(210px, 1fr)); gap: 10px; margin: 8px 0 14px; }
    .card, .tile { display: flex; flex-direction: column; gap: 4px; align-items: stretch; text-align: left; background: #26231f;
      border: 1px solid #3a352d; border-radius: 10px; padding: 12px; min-width: 0; }
    .c-name { font-weight: 600; }
    .c-sum { display: -webkit-box; -webkit-line-clamp: 3; -webkit-box-orient: vertical; overflow: hidden; }
    .c-tags { display: flex; flex-wrap: wrap; gap: 6px; margin-top: auto; padding-top: 4px; font-size: 12px; color: #a69d8e; }
    .c-tag { border: 1px solid #3f3a32; border-radius: 999px; padding: 1px 8px; }
    .c-tag.on { border-color: #d4af37; color: #d4af37; }
    .c-oros { font-size: 12px; color: #d4af37; }
    .c-first { background: #26231f; border: 1px solid #d4af37; border-radius: 10px; padding: 10px 12px; margin: 10px 0 6px; }
    @media (max-width: 640px) {
      .panel.center { top: 0; height: 100vh; max-height: 100vh; width: 100vw; border-radius: 0; }
      .c-body { flex-direction: column; }
      .c-nav { width: auto; display: flex; gap: 4px; overflow-x: auto; border-right: 0; border-bottom: 1px solid #3a352d; padding: 8px; }
      .c-nav button { display: inline-block; width: auto; white-space: nowrap; margin: 0; }
      .cards, .tiles { grid-template-columns: 1fr; }
    }
  `;

  let state = {};
  // orOS Portable / desktop apps: the parts this computer offers. orOS USB
  // sends no caps and has everything.
  const portable = () => state.platform === "portable";
  const has = (k) => !state.caps || !!state.caps[k];
  // The first status of a portable copy takes back what only the USB
  // kiosk wants (osk.js's always-on keyboard, the Network button's place).
  function applyPlatform() {
    // orOS's Settings › Report a problem offers "Save with this computer's
    // logs" while this is set (see "Problem report from orOS" below).
    // orOS's Settings › System › About this device names the orOS form
    // from this (orOS DEVINFO-1); only "usb" or "portable".
    document.documentElement.setAttribute("data-oros-sys-platform", portable() ? "portable" : "usb");
    // orOS's Storage card (orOS STORE-1): "free total" in bytes of the
    // disk orOS's data is on; whole numbers only.
    const dk = state.disk;
    if (dk && Number.isSafeInteger(dk.free) && Number.isSafeInteger(dk.total) && dk.total > 0 && dk.free >= 0) {
      document.documentElement.setAttribute("data-oros-sys-disk", dk.free + " " + dk.total);
    } else document.documentElement.removeAttribute("data-oros-sys-disk");
    // orOS's menu shows "Software Center" while this is set (SC-3); it
    // opens it with the event "oros-soft" ("open").
    if (centerShelves().length) document.documentElement.setAttribute("data-oros-sys-soft", "1");
    else document.documentElement.removeAttribute("data-oros-sys-soft");
    if (has("report")) document.documentElement.setAttribute("data-oros-report", "1");
    else document.documentElement.removeAttribute("data-oros-report");
    // orOS's Settings › Device shows the Computer card while this is set
    // and asks with "oros-sysinfo" (see "Computer card" below).
    if (has("sysinfo")) document.documentElement.setAttribute("data-oros-sysinfo", "1");
    else document.documentElement.removeAttribute("data-oros-sysinfo");
    // orOS Studio shows the Low latency switch in its own settings while
    // this is set and asks with "oros-audio" (see "Low latency from Studio").
    if (has("audio")) document.documentElement.setAttribute("data-oros-audio", "1");
    else document.documentElement.removeAttribute("data-oros-audio");
    // orOS's "Check for updates" opens our System update while this is
    // set: orOS itself comes with the system here, not from the web (see
    // "Updates from orOS" below).
    if (portable() ? has("update") : !state.notOwner) document.documentElement.setAttribute("data-oros-sys-update", "1");
    else document.documentElement.removeAttribute("data-oros-sys-update");
    powerAtSync();
    if (!portable()) return;
    document.documentElement.removeAttribute("data-oros-kiosk");
    if (has("wifi")) document.documentElement.setAttribute("data-oros-qs-sys", "1");
    else document.documentElement.removeAttribute("data-oros-qs-sys");
    if (webBtn) webBtn.hidden = !has("web");
    if (torBtn) torBtn.hidden = !has("tor");
  }
  // Shut down later (orOS PWR-AT, Soffitta tool 1 = orOS proposal P1):
  // orOS's Quick settings › Power › Later… draws the form, the countdown
  // and the notice a minute before; this part only passes them to the
  // host, which keeps the timer even with orOS closed (powerat.go here,
  // launcher/powerat.go in orOS Portable).
  //   <html data-oros-power-at-caps="off reboot sleep [hibernate]">
  //     while the host can keep a timer (the actions this computer has);
  //   <html data-oros-power-at="<end, ms> <action>"> while one runs;
  //   orOS fires "oros-power-at" with a string: "set <action> <seconds>",
  //     "cancel" or "get", and hears "oros-power-at-done" ("ok" / "err").
  // Only those strings pass; the host checks the action and the seconds
  // (60..86400) again.
  const POWER_AT_ACTIONS = ["off", "reboot", "sleep", "hibernate"];
  function powerAtPaint(r) {
    const de = document.documentElement;
    if (!r || !r.ok || !Array.isArray(r.actions)) return false;
    const acts = r.actions.filter((a) => POWER_AT_ACTIONS.includes(a));
    if (acts.length) de.setAttribute("data-oros-power-at-caps", acts.join(" "));
    else de.removeAttribute("data-oros-power-at-caps");
    if (POWER_AT_ACTIONS.includes(r.action) && Number.isSafeInteger(r.at) && r.at > 0) de.setAttribute("data-oros-power-at", r.at + " " + r.action);
    else de.removeAttribute("data-oros-power-at");
    return true;
  }
  function powerAtSync() {
    if (!has("powerAt")) return;
    call({ cmd: "power.timer" }).then(powerAtPaint);
  }
  document.addEventListener("oros-power-at", async (e) => {
    const d = typeof e.detail === "string" ? e.detail : "";
    const m = /^set (off|reboot|sleep|hibernate) (\d{2,5})$/.exec(d);
    let r;
    if (m) r = await call({ cmd: "power.at", kind: m[1], value: Number(m[2]) });
    else if (d === "cancel") r = await call({ cmd: "power.cancel" });
    else if (d === "get") r = await call({ cmd: "power.timer" });
    else return;
    const done = powerAtPaint(r);
    document.dispatchEvent(new CustomEvent("oros-power-at-done", { detail: done ? "ok" : "err" }));
  });

  // Computer card (orOS Q3, Soffitta wave 2 tool 10): orOS fires
  // "oros-sysinfo" (detail "get") and hears "oros-sysinfo-done" with a JSON
  // string { ok, info: { os, model, cpu, cores, ramMB, disks: [{ name,
  // totalMB, freeMB }], ips, uptimeS } }. Only these fields, as short
  // strings and whole numbers, cross over.
  const siText = (v) => (typeof v === "string" ? v.replace(/[\u0000-\u001f\u007f]/g, " ").slice(0, 120) : "");
  const siNum = (v) => (Number.isSafeInteger(v) && v >= 0 ? v : 0);
  document.addEventListener("oros-sysinfo", async (e) => {
    if (e.detail !== "get" || !has("sysinfo")) return;
    const r = await call({ cmd: "sysinfo" });
    const i = r && r.ok && r.info && typeof r.info === "object" ? r.info : null;
    const out = { ok: !!i };
    if (i) out.info = {
      os: siText(i.os), model: siText(i.model), cpu: siText(i.cpu), cores: siNum(i.cores), ramMB: siNum(i.ramMB),
      disks: (Array.isArray(i.disks) ? i.disks : []).slice(0, 16).filter((d) => d && typeof d === "object")
        .map((d) => ({ name: siText(d.name), totalMB: siNum(d.totalMB), freeMB: siNum(d.freeMB) })).filter((d) => d.name && d.totalMB),
      ips: (Array.isArray(i.ips) ? i.ips : []).slice(0, 16).filter((a) => typeof a === "string" && /^[0-9a-fA-F:.]{2,45}$/.test(a)),
      uptimeS: siNum(i.uptimeS)
    };
    document.dispatchEvent(new CustomEvent("oros-sysinfo-done", { detail: JSON.stringify(out) }));
  });

  // The browser's spell-check dictionaries follow orOS's languages (orOS
  // LANG-DL Λ5): Settings › Language & search › Languages for your texts
  // keeps them in the page's localStorage "oros-langs" ({ code: [parts] })
  // and fires "oros-langs-changed" after a change. The codes whose spell
  // checking was chosen go to the host ("dicts.set", dicts.go), which
  // downloads Chromium's own dictionary for each from oros-models; the
  // browser uses it from its next start. Only language codes cross over.
  let dictsSent = null;
  const dictsSync = async () => {
    if (!has("dicts")) return;
    let o = null;
    try { o = JSON.parse(localStorage.getItem("oros-langs") || "null"); } catch (err) { o = null; }
    const langs = o && typeof o === "object" && !Array.isArray(o)
      ? Object.keys(o).filter((c) => /^[a-z]{2,3}$/.test(c) && Array.isArray(o[c]) && o[c].indexOf("spell") !== -1).sort().slice(0, 40)
      : [];
    const key = langs.join(",");
    if (key === dictsSent) return;
    dictsSent = key;
    const r = await call({ cmd: "dicts.set", langs });
    if (!r || !r.ok) dictsSent = null; // tried again at the next change or start
  };
  document.addEventListener("oros-langs-changed", () => { dictsSync(); });
  window.addEventListener("storage", (e) => { if (e.key === "oros-langs") dictsSync(); });

  // Low latency from Studio (orOS ΠΡΦ-4 part B, LAT-1): orOS Studio fires
  // "oros-audio" with a JSON string { op: "get" } or { op: "set", on, value }
  // and hears "oros-audio-done" with a JSON string { ok, low, quantum,
  // quantums, rate, kernel, restart, error }: the same switch as System ›
  // Sound › Low latency (Studio), through the same audio.get / audio.set.
  const auNum = (v, max) => (Number.isSafeInteger(v) && v > 0 && v <= max ? v : 0);
  const auReply = (a) => {
    const out = { ok: !!(a && a.ok) };
    if (!out.ok) { out.error = siText(a && a.error) || "audio"; return out; }
    out.low = !!a.low;
    out.quantum = auNum(a.quantum, 8192);
    out.quantums = (Array.isArray(a.quantums) ? a.quantums : []).map((n) => auNum(n, 8192)).filter(Boolean).slice(0, 8);
    out.rate = auNum(a.rate, 768000);
    out.kernel = !!a.kernel;
    if (a.restart) out.restart = true;
    if (a.kernelError || a.quantumError) out.error = siText(a.kernelError || a.quantumError);
    return out;
  };
  document.addEventListener("oros-audio", async (e) => {
    if (!has("audio") || typeof e.detail !== "string" || e.detail.length > 200) return;
    let q;
    try { q = JSON.parse(e.detail); } catch (err) { return; }
    if (!q || (q.op !== "get" && q.op !== "set")) return;
    let r;
    if (q.op === "get") r = await call({ cmd: "audio.get" });
    else {
      const set = await call({ cmd: "audio.set", on: q.on === true, value: auNum(q.value, 8192) });
      r = set && set.ok ? Object.assign(await call({ cmd: "audio.get" }), { restart: set.restart, kernelError: set.kernelError, quantumError: set.quantumError }) : set;
    }
    document.dispatchEvent(new CustomEvent("oros-audio-done", { detail: JSON.stringify(auReply(r)) }));
  });

  // Free up space (orOS P2, Files › Space): orOS fires "oros-clean" with a
  // JSON string { op: "cats" | "scan" | "run", cats: [ids], id } and
  // hears "oros-clean-done" with a JSON string { id, ok, cats: [{ id,
  // files, bytes, skipped, busy }] }. Only the fixed category ids pass;
  // the host builds every path itself (oros-system / launcher clean.go)
  // and removes only what its last scan listed. No file names come back.
  const CLEAN_CATS = ["temp", "thumbs", "trash", "crash", "shader", "browser"];
  const CLEAN_BUSY = ["firefox", "chrome", "chromium", "edge"];
  const cleanNum = (v) => (Number.isSafeInteger(v) && v >= 0 ? v : 0);
  document.addEventListener("oros-clean", async (e) => {
    let q;
    try { q = JSON.parse(typeof e.detail === "string" ? e.detail : ""); } catch (err) { return; }
    if (!q || typeof q !== "object") return;
    const id = typeof q.id === "string" && /^[\w-]{1,40}$/.test(q.id) ? q.id : "";
    const cats = Array.isArray(q.cats) ? [...new Set(q.cats.filter((c) => CLEAN_CATS.includes(c)))] : [];
    let r;
    if (q.op === "cats") r = await call({ cmd: "clean.cats" });
    else if ((q.op === "scan" || q.op === "run") && cats.length) r = await call({ cmd: "clean." + q.op, cats });
    else return;
    const out = { id, ok: !!(r && r.ok) };
    if (out.ok && q.op === "cats") out.cats = (Array.isArray(r.cats) ? r.cats : []).filter((c) => CLEAN_CATS.includes(c));
    else if (out.ok) {
      out.cats = (Array.isArray(r.cats) ? r.cats : []).filter((c) => c && CLEAN_CATS.includes(c.id)).map((c) => ({
        id: c.id, files: cleanNum(c.files), bytes: cleanNum(c.bytes), skipped: cleanNum(c.skipped),
        busy: Array.isArray(c.busy) ? c.busy.filter((b) => CLEAN_BUSY.includes(b)) : [],
        error: c.error ? "unavailable" : ""
      }));
    } else out.error = r && r.error === "scan first" ? "scan first" : "failed";
    document.dispatchEvent(new CustomEvent("oros-clean-done", { detail: JSON.stringify(out) }));
  });

  // A power command on a computer that is not orOS's own asks first: the
  // first click turns the button into "…? Click again", which stays for
  // five seconds.
  function confirmButton(b, label, run) {
    let armed = 0;
    b.textContent = label;
    b.addEventListener("click", (e) => {
      e.stopPropagation();
      if (!portable() || Date.now() - armed < 5000) { armed = 0; b.textContent = label; run(); return; }
      armed = Date.now();
      b.textContent = t("sure", { a: label });
      setTimeout(() => { if (armed && Date.now() - armed >= 5000) { armed = 0; b.textContent = label; } }, 5100);
    });
    return b;
  }
  // The window and leaving orOS go through bg.js (chrome.windows).
  const setWindow = (mode) => call({ cmd: "window.mode", mode }).then(refresh);
  const exitOros = () => call({ cmd: "session.exit" });
  const openBtSettings = () => { qsCloseShell(); call({ cmd: "bt.settings" }); };
  let webBtn = null, torBtn = null, torTimer = null;
  let btn = null, host = null, root = null, panel = null, view = "main", pollTimer = null;

  // setInterval for async checks: a tick waits while the last one is still
  // waiting for its answer, so a slow answer never runs the end twice.
  const poll = (fn, ms) => {
    let busy = false;
    return setInterval(async () => {
      if (busy) return;
      busy = true;
      try { await fn(); } finally { busy = false; }
    }, ms);
  };
  const el = (tag, attrs, ...kids) => {
    const n = document.createElement(tag);
    for (const [k, v] of Object.entries(attrs || {})) {
      if (k === "class") n.className = v;
      else if (k === "html") n.innerHTML = v;
      else if (k.startsWith("on")) n.addEventListener(k.slice(2), v);
      else if (v !== false && v != null) n.setAttribute(k, v === true ? "" : v);
    }
    for (const kid of kids) if (kid != null) n.append(kid);
    return n;
  };

  function paintButton() {
    if (!btn) return;
    let icon = has("wifi") ? ICON.wifiOff : ICON.gear;
    if (state.wired) icon = ICON.wired;
    else if (state.wifi) icon = ICON.wifi;
    let txt = "";
    if (state.battery) txt = " " + state.battery.percent + "%";
    btn.innerHTML = icon + '<span style="margin-left:4px">' + txt + "</span>";
    btn.title = t("system");
    // orOS's Quick settings shows the battery from this.
    if (state.battery) document.documentElement.setAttribute("data-oros-sys-battery", state.battery.percent + ":" + (state.battery.charging ? 1 : 0));
    else document.documentElement.removeAttribute("data-oros-sys-battery");
    // orOS's screen lock offers Windows Hello or a fingerprint from this
    // ("oros-bio" below); the host says what the computer really has.
    if (has("bio")) document.documentElement.setAttribute("data-oros-sys-bio", "1");
    else document.documentElement.removeAttribute("data-oros-sys-bio");
    // orOS's Night Light leaves its CSS filter to the screen's real gamma
    // while this is set ("oros-night" below).
    if (state.night && (!portable() || has("night"))) document.documentElement.setAttribute("data-oros-sys-night", "1");
    else document.documentElement.removeAttribute("data-oros-sys-night");
    qsStep();
    lockFill(false);       // a lock screen that opened before the first status
  }

  // Night Light from orOS (nightlight.js): while data-oros-sys-night is
  // set the page sends the colour temperature in kelvin as a string ("0" =
  // normal colours) whenever it changes; oros-system sets the screen's
  // gamma with wlsunset (system/night.go). Only the latest value counts.
  let nightWant = null, nightBusy = false;
  document.addEventListener("oros-night", async (ev) => {
    const k = Math.round(Number(String(ev.detail)));
    if (!isFinite(k) || k < 0 || k > 10000) return;
    nightWant = k;
    if (nightBusy) return;
    nightBusy = true;
    try {
      while (nightWant !== null) {
        const v = nightWant;
        nightWant = null;
        const r = await call({ cmd: "night.set", value: v });
        // No gamma control in this compositor: orOS takes its own filter back.
        if (r && r.night === false) { state.night = false; paintButton(); nightWant = null; }
      }
    } finally { nightBusy = false; }
  });

  // Problem report from orOS: Settings sends its own part (already shown
  // to the person) as a JSON string; the host adds this computer's logs
  // and saves one file in Downloads. Details are strings both ways, so
  // they cross between the page and this script unchanged.
  let reportBusy = false;
  document.addEventListener("oros-report", async (ev) => {
    const answer = (r) => document.dispatchEvent(new CustomEvent("oros-report-done", { detail: JSON.stringify(r) }));
    let web = "";
    try { web = String(JSON.parse(String(ev.detail)).text || ""); } catch (e) {}
    if (!web || !has("report")) { answer({ ok: false, error: "not available" }); return; }
    if (reportBusy) { answer({ ok: false, error: "busy" }); return; }
    reportBusy = true;
    const r = await call({ cmd: "report", web: web.slice(0, 512 * 1024) });
    reportBusy = false;
    answer(r.ok ? { ok: true, file: String(r.file || "") } : { ok: false, error: String(r.error || "error") });
  });

  async function refresh() {
    const r = await call({ cmd: "status" });
    if (r.ok) { state = r; applyPlatform(); aiRefresh(); claudeRefresh(); readyNotice(r); dictsSync(); }
    paintButton();
    if (panel && view === "main" && main) paintMain();
  }

  // Power profiles (oros-system power.go): Energy saver, Balanced and
  // Performance where power-profiles-daemon runs.
  async function showEnergy(box) {
    const r = await call({ cmd: "power.profiles" });
    if (!r.ok || !r.available || !box.isConnected) { box.replaceChildren(); return; }
    const row = el("div", { class: "row", role: "group", "aria-label": t("energy") });
    for (const p of r.choices) {
      const b = el("button", { "aria-pressed": String(p === r.current), class: p === r.current ? "primary" : "",
        onclick: async () => {
          const s = await call({ cmd: "power.profile", profile: p });
          if (!s.ok) { toast(t("error", { e: s.error })); return; }
          showEnergy(box);
        } }, t("prof_" + p.replace("-", "_")));
      row.append(b);
    }
    box.replaceChildren(el("h3", {}, t("energy")), row, el("div", { class: "muted" }, t("energyHint")));
  }

  // A new system waits for the next start (the automatic update or System
  // update): said once per version, with Restart now, for the owner.
  function readyNotice(r) {
    const v = r.updateReady;
    if (!v || r.notOwner || portable()) return;
    try { if (sessionStorage.getItem("oros-update-ready") === v) return; sessionStorage.setItem("oros-update-ready", v); } catch (e) {}
    toast(t("updateReady", { v }), { label: t("restart"), fn: () => call({ cmd: "power.reboot" }) });
  }

  function close() {
    if (host) host.remove();
    host = root = panel = main = null;
    view = "main";
    clearInterval(pollTimer);
    document.removeEventListener("keydown", onKey, true);
    document.removeEventListener("mousedown", onOutside, true);
  }
  const onKey = (e) => { if (e.key === "Escape" && view !== "installing") close(); };
  const onOutside = (e) => {
    if (view === "installing") return;
    if (host && !e.composedPath().includes(host) && !e.composedPath().includes(btn)) close();
  };

  function open() {
    if (host) { close(); return; }
    host = el("div", { id: "oros-system-panel" });
    root = host.attachShadow({ mode: "open" });
    root.append(el("style", {}, CSS));
    panel = el("div", { class: "panel", role: "dialog", "aria-label": t("system") });
    root.append(panel);
    document.body.append(host);
    document.addEventListener("keydown", onKey, true);
    document.addEventListener("mousedown", onOutside, true);
    // Which panel to build depends on the edition: wait for the first
    // status if it has not come yet.
    if (state.ok) { renderMain(); refresh(); }
    else refresh().then(() => { if (panel) renderMain(); });
  }

  // The main view is built once per opening; refresh() only repaints its
  // status parts, so a scanned network list or a password being typed stays.
  let main = null;

  function renderMain() {
    view = "main";
    panel.replaceChildren();
    const wifiText = el("span", { class: "grow" });
    const sw = el("button", { class: "switch", "aria-label": t("wifi"),
      onclick: async () => { await call({ cmd: "wifi.radio", on: !state.wifiOn }); await refresh(); } });
    const list = el("div", {});
    const nets = el("div", {}, el("div", { class: "row", style: "margin-top:6px" },
      el("button", { onclick: () => scan(list) }, t("networks"))), list);
    const range = el("input", { type: "range", min: "0", max: "100", "aria-label": t("sound") });
    range.addEventListener("change", () => call({ cmd: "volume.set", value: Number(range.value) }).then(refresh));
    const mute = el("button", { onclick: () => call({ cmd: "volume.mute", on: !state.muted }).then(refresh) });
    const soundRow = el("div", { class: "row" }, el("div", { class: "grow" }, range), mute);
    const noSound = el("div", { class: "muted" }, t("noSound"));
    const battery = el("div", { class: "muted", style: "margin-top:12px" });
    const energyBox = el("div", {});
    // Brightness: only on screens with a backlight (laptops).
    const light = el("input", { type: "range", min: "5", max: "100", "aria-label": t("brightness") });
    // Follows the slider while it moves, one call at a time.
    let lightBusy = false;
    const sendLight = async () => {
      if (lightBusy) return;
      lightBusy = true;
      const v = light.value;
      await call({ cmd: "brightness.set", value: Number(v) });
      lightBusy = false;
      if (light.value !== v) sendLight();
    };
    light.addEventListener("input", sendLight);
    const screenBox = el("div", {}, el("h3", {}, t("screen")), el("div", { class: "row" }, el("span", {}, t("brightness")), el("div", { class: "grow" }, light)));
    const timeBox = el("div", {});
    const audioBox = el("div", {});
    const btBox = el("div", {});
    const printBox = el("div", {});
    const cardBox = el("div", {});
    const fwBox = el("div", {});
    const bkBox = el("div", {});
    const tidyBox = el("div", {});
    const install = el("div", { style: "margin-top:14px" }, el("button", { style: "width:100%", onclick: renderInstall }, t("install")));
    const disksBox = el("div", {});
    const updateBox = el("div", { id: "oros-update-section" });
    const deskBox = el("div", {});
    const driveBox = el("div", {});
    const gpuBox = el("div", {});
    const reportMsg = el("div", {});
    const reportBtn = el("button", { style: "width:100%", onclick: async () => {
      reportBtn.disabled = true;
      reportMsg.replaceChildren(el("div", { class: "muted" }, t("reportMaking")));
      const r = await call({ cmd: "report" });
      reportBtn.disabled = false;
      reportMsg.replaceChildren(el("div", { class: r.ok ? "msg" : "msg err" }, r.ok ? t(portable() ? "reportSavedPc" : "reportSaved", { f: r.file }) : t("error", { e: r.error })));
    } }, t("report"));
    if (portable()) {
      renderPortable({ wifiText, sw, nets, list, range, mute, soundRow, noSound, battery, light, screenBox, updateBox, reportBtn, reportMsg });
      return;
    }
    panel.append(el("h2", {}, t("system")),
      el("h3", {}, t("wifi")), el("div", { class: "row" }, wifiText, sw), nets,
      el("h3", {}, t("sound")), soundRow, noSound, audioBox, battery, energyBox, screenBox,
      btBox,
      el("h3", {}, t("printers")), printBox,
      cardBox,
      el("h3", {}, t("time")), timeBox,
      deskBox,
      el("h3", {}, t("disks")), disksBox,
      // With users on the stick only the owner updates or installs the
      // system (oros-system refuses the others too).
      ...(state.notOwner ? [] : [el("h3", {}, t("update")), updateBox, install]),
      ...(state.notOwner ? [] : [el("h3", {}, t("fw")), fwBox]),
      el("h3", {}, t("bk")), bkBox,
      el("h3", {}, t("td")), tidyBox,
      driveBox,
      gpuBox,
      // Tor, local AI, Claude, Windows plugins, REAPER, the programs and
      // developer mode are in the Software Center (SC-2).
      centerLine(),
      el("div", { style: "margin-top:10px" }, reportBtn, reportMsg),
      el("div", { class: "power" },
        el("button", { onclick: () => call({ cmd: "power.sleep" }) }, t("sleep")),
        el("button", { onclick: () => call({ cmd: "power.reboot" }) }, t("restart")),
        el("button", { class: "primary", html: ICON.power + " " + t("shutdown"), onclick: () => call({ cmd: "power.off" }) })));
    main = { wifiText, sw, nets, list, range, mute, soundRow, noSound, battery, install, light, screenBox };
    showEnergy(energyBox);
    paintMain();
    showTime(timeBox, false);
    showBluetooth(btBox);
    showAudio(audioBox);
    showPrinters(printBox);
    showCards(cardBox);
    if (!state.notOwner) showFirmware(fwBox);
    showBackup(bkBox);
    showTidy(tidyBox);
    showUpdate(updateBox);
    showDisks(disksBox);
    showDesk(deskBox);
    showDrive(driveBox);
    showGPUBox(gpuBox);
  }

  // Power, keyboard and the screen reader (orOS USB, oros-system desk.go).
  // Screen and sleep times apply at once; a new keyboard and turning the
  // reader on need orOS to start again, which asks first.
  async function showDesk(box) {
    const r = await call({ cmd: "desk.get" });
    if (!r.ok || !box.isConnected) return;
    const d = r.desk;
    const msg = el("div", {});
    const save = async (part) => {
      const s = await call({ cmd: "desk.set", desk: part });
      if (!s.ok) msg.replaceChildren(el("div", { class: "msg err" }, t("error", { e: s.error })));
      return s;
    };
    const span = (m) => m === 0 ? t("never") : m % 60 === 0 ? t("hours", { n: m / 60 }) : t("minutes", { n: m });
    const pick = (label, list, value, key) => {
      const sel = el("select", { "aria-label": label, onchange: () => save({ [key]: Number(sel.value) }) });
      for (const m of list) sel.append(el("option", { value: String(m), selected: m === value }, span(m)));
      return el("div", { style: "margin:6px 0" }, el("div", { class: "muted" }, label), sel);
    };
    // Keyboard: the chosen layouts in order, then the others.
    const names = (() => { try { return new Intl.DisplayNames([lang()], { type: "region" }); } catch (e) { return null; } })();
    const REGION = { us: "US", gb: "GB", gr: "GR", de: "DE", fr: "FR", es: "ES", it: "IT", pt: "PT", nl: "NL", be: "BE", ch: "CH", at: "AT",
      se: "SE", no: "NO", dk: "DK", fi: "FI", pl: "PL", cz: "CZ", sk: "SK", hu: "HU", ro: "RO", bg: "BG", rs: "RS", hr: "HR", si: "SI",
      al: "AL", tr: "TR", ru: "RU", ua: "UA", il: "IL" };
    const baseName = (l) => l === "ara" ? "العربية (ara)" : ((names && REGION[l] && names.of(REGION[l])) || l) + " (" + l + ")";
    // "gr:polytonic" is a variant of gr (K5): its name after the layout's.
    const layName = (l) => {
      const [b, v] = l.split(":");
      return v ? baseName(b) + " · " + (TEXT[lang()]["kbV_" + v] ? t("kbV_" + v) : v) : baseName(b);
    };
    let chosen = d.layouts.slice();
    const kbList = el("div", { style: "max-height:150px;overflow:auto;margin:6px 0" });
    const paintKb = () => {
      const order = chosen.concat(r.layoutChoices.filter((l) => !chosen.includes(l)));
      kbList.replaceChildren(...order.map((l) => {
        const i = chosen.indexOf(l);
        const cb = el("input", { type: "checkbox", checked: i >= 0, onchange: () => {
          if (cb.checked && chosen.length >= 4) { cb.checked = false; msg.replaceChildren(el("div", { class: "msg err" }, t("kbMax"))); return; }
          chosen = cb.checked ? chosen.concat(l) : chosen.filter((x) => x !== l);
          if (!chosen.length) chosen = [l];
          paintKb();
        } });
        return el("label", { class: "row" }, cb, el("span", { class: "grow" }, (i >= 0 ? (i + 1) + ". " : "") + layName(l)));
      }));
    };
    paintKb();
    const sw = el("select", { "aria-label": t("kbSwitch") });
    for (const k of r.switchChoices) sw.append(el("option", { value: k, selected: k === d.switch }, t("kbSw_" + k)));
    const apply = el("button", { style: "width:100%", onclick: async () => {
      const s = await save({ layouts: chosen, switch: sw.value });
      if (!s.ok) return;
      if (confirm(t("kbApplyAsk"))) call({ cmd: "session.restart" });
      else msg.replaceChildren(el("div", { class: "msg" }, t("kbPending")));
    } }, t("kbApply"));
    // Screen reader
    const rd = el("button", { class: "switch" + (d.reader ? " on" : ""), "aria-label": t("reader"), "aria-pressed": d.reader ? "true" : "false",
      disabled: !r.readerAvailable, onclick: () => toggleReader() });
    const dispBox = el("div", {});
    box.replaceChildren(
      el("h3", {}, t("screens")), dispBox,
      el("h3", {}, t("power")), pick(t("screenOff"), r.screenOffChoices, d.screenOff, "screenOff"),
      pick(t("sleepAfter"), r.sleepChoices, d.sleep, "sleep"), el("div", { class: "muted" }, t("powerHint")),
      el("h3", {}, t("keyboard")), el("div", { class: "muted" }, t("kbHint")), kbList,
      el("div", { class: "muted" }, t("kbSwitch")), sw, el("div", { class: "row", style: "margin-top:6px" }, apply),
      el("h3", {}, t("a11y")), el("div", { class: "row" }, el("span", { class: "grow" }, t("reader")), rd),
      el("div", { class: "muted" }, r.readerAvailable ? t("readerHint") : t("readerNone")), msg);
    showDisplays(dispBox, msg);
  }

  // Screens (oros-system display.go): duplicate / extend / only one, and
  // each screen's resolution and size. Applied at once.
  async function showDisplays(box, msg) {
    const r = await call({ cmd: "display.list" });
    if (!r.ok || !box.isConnected) { box.replaceChildren(); return; }
    const d = r.display || { mode: "extend" };
    const outs = r.outputs || [];
    const set = async (part) => {
      const s = await call({ cmd: "display.set", desk: Object.assign({}, d, part) });
      if (!s.ok) msg.replaceChildren(el("div", { class: "msg err" }, t("error", { e: s.error })));
      showDisplays(box, msg);
    };
    const parts = [];
    if (outs.length >= 2) {
      const sel = el("select", { "aria-label": t("dispMode"), onchange: () => set({ mode: sel.value }) });
      for (const m of r.modes) sel.append(el("option", { value: m, selected: m === d.mode }, t("disp_" + m)));
      parts.push(el("div", { class: "muted" }, t("dispMode")), sel, el("div", { class: "muted" }, t("dispHint")));
    } else parts.push(el("div", { class: "muted" }, t("dispOne")));
    for (const o of outs) {
      const pref = (d.outputs || {})[o.name] || {};
      const res = el("select", { "aria-label": t("dispRes"), onchange: () => set({ outputs: Object.assign({}, d.outputs, { [o.name]: Object.assign({}, pref, { res: res.value }) }) }) });
      for (const x of o.resolutions) res.append(el("option", { value: x, selected: x === (pref.res || o.res) }, x.replace("x", " × ")));
      const sc = el("select", { "aria-label": t("dispScale"), onchange: () => set({ outputs: Object.assign({}, d.outputs, { [o.name]: Object.assign({}, pref, { scale: Number(sc.value) }) }) }) });
      for (const x of r.scales) sc.append(el("option", { value: String(x), selected: x === (pref.scale || 1) }, Math.round(x * 100) + "%"));
      parts.push(el("div", { style: "margin-top:8px" }, el("b", {}, o.internal ? t("dispBuiltIn") : (o.label || o.name)),
        el("div", { class: "row" }, el("div", { class: "grow" }, res), el("div", { style: "width:90px" }, sc))));
    }
    box.replaceChildren(...parts);
  }

  // The screen reader on or off (panel switch, Ctrl+Alt+Shift+J). Turning
  // it on saves the choice and starts orOS again: Chromium gives Orca the
  // page only when it starts with accessibility on; oros-kiosk then starts
  // Orca in orOS's language.
  async function toggleReader() {
    const r = await call({ cmd: "desk.get" });
    if (!r.ok || !r.readerAvailable) { toast(t("readerNone")); return; }
    const on = !r.desk.reader;
    const pageLang = String(localStorage.getItem("oros-lang") || navigator.language || "en").slice(0, 2);
    if (on && !r.readerReady && !confirm(t("readerAsk"))) return;
    const s = await call({ cmd: "desk.set", desk: { reader: on, readerLang: ["en", "el"].includes(pageLang) ? pageLang : "en" } });
    if (!s.ok) { toast(t("error", { e: s.error })); return; }
    toast(t(on ? "readerOn" : "readerOff"));
    if (on) setTimeout(() => call({ cmd: "session.restart" }), 1200);
    if (host && view === "main") renderMain();
  }

  // A short message at the bottom of the screen, with an optional button.
  let toastBox = null, toastTimer = null;
  function toast(text, action) {
    if (!toastBox) {
      toastBox = document.createElement("div");
      const sh = toastBox.attachShadow({ mode: "open" });
      sh.append(el("style", {}, `.t { position: fixed; left: 50%; bottom: 24px; transform: translateX(-50%); z-index: 2147483001;
        max-width: calc(100vw - 32px); box-sizing: border-box; display: flex; gap: 10px; align-items: center;
        background: #1f1d1a; color: #e8e4dc; border: 1px solid #3a352d; border-radius: 12px; padding: 10px 14px;
        font: 14px/1.4 system-ui, "Noto Sans", sans-serif; box-shadow: 0 12px 40px rgba(0,0,0,.5); }
        button { font: inherit; background: #d4af37; color: #1b1a18; border: none; border-radius: 8px; padding: 6px 10px; font-weight: 600; cursor: pointer; }`),
        el("div", { class: "t", role: "status" }));
    }
    const box = toastBox.shadowRoot.querySelector(".t");
    box.replaceChildren(el("span", {}, text));
    if (action) box.append(el("button", { onclick: () => { toastBox.remove(); action.fn(); } }, action.label));
    document.documentElement.append(toastBox);
    clearTimeout(toastTimer);
    toastTimer = setTimeout(() => toastBox.remove(), 6000);
  }

  // PrtSc (or Ctrl+Alt+Shift+G): the whole screen into the signed-in
  // user's Pictures/Screenshots (grim through labwc), shown in Files ›
  // This computer. Only orOS USB; one at a time.
  let shotBusy = false;
  async function takeShot() {
    if (shotBusy) return;
    shotBusy = true;
    try {
      const r = await call({ cmd: "screenshot" });
      if (!r.ok) { toast(t("shotFail", { e: r.error })); return; }
      toast(t("shotSaved"), { label: t("shotOpen"),
        fn: () => document.dispatchEvent(new CustomEvent("oros-files-open", { detail: String(r.folder || "/home/Pictures") })) });
    } finally {
      shotBusy = false;
    }
  }
  // Ctrl+Alt+Shift+D: the next way of using two screens, like Win+P.
  async function cycleDisplays() {
    const l = await call({ cmd: "display.list" });
    if (!l.ok || (l.outputs || []).length < 2) { toast(t("dispOne")); return; }
    const r = await call({ cmd: "display.cycle" });
    if (!r.ok) { toast(t("error", { e: r.error })); return; }
    toast(t("dispNow", { m: t("disp_" + r.display.mode) }));
  }
  // orOS's shortcuts are all Ctrl+Alt+Shift+<key>; these three are orOS
  // USB's own (shell SC_DEFS "usb-shot", default G, "usb-reader", default
  // J, and "usb-display", default D), listed and rebindable in orOS's Settings but run here.
  // This script cannot see the page's objects, so the shell keeps the
  // current key in <html data-oros-sc-usb-shot="KeyG"> and
  // data-oros-sc-usb-reader, data-oros-sc-usb-display (an empty value: turned off); an older orOS
  // without them gets the defaults. PrtSc arrives as a key here: labwc has
  // no shortcuts of its own.
  const scKey = (id, def) => {
    const v = document.documentElement.getAttribute("data-oros-sc-" + id);
    return v === null ? def : v;
  };
  document.addEventListener("keydown", (e) => {
    if (portable() || !state.ok) return;
    const combo = e.ctrlKey && e.altKey && e.shiftKey && !e.metaKey;
    const shot = scKey("usb-shot", "KeyG"), reader = scKey("usb-reader", "KeyJ"), disp = scKey("usb-display", "KeyD");
    if (e.key === "PrintScreen" || (combo && shot && e.code === shot)) { e.preventDefault(); e.stopPropagation(); takeShot(); }
    else if (combo && reader && e.code === reader) { e.preventDefault(); e.stopPropagation(); toggleReader(); }
    else if (combo && disp && e.code === disp) { e.preventDefault(); e.stopPropagation(); cycleDisplays(); }
  }, true);

  // The panel of orOS Portable and the desktop apps: only what the
  // launcher offers on this computer. Bluetooth opens the computer's own
  // settings (pairing stays where it is safe and familiar).
  function renderPortable(p) {
    const parts = [el("h2", {}, t("system"))];
    if (has("wifi")) parts.push(el("h3", {}, t("wifi")), el("div", { class: "row" }, p.wifiText, p.sw), p.nets);
    if (has("btSettings")) {
      parts.push(el("h3", {}, t("bt")), el("button", { style: "width:100%", onclick: openBtSettings }, t("btSettings")));
    }
    if (has("sound")) parts.push(el("h3", {}, t("sound")), p.soundRow, p.noSound);
    parts.push(p.battery);
    if (has("screen")) parts.push(p.screenBox);
    if (has("update")) parts.push(el("h3", {}, t("appUpdate")), p.updateBox);
    // Tor, local AI and Claude: in the Software Center (SC-2).
    if (centerShelves().length) parts.push(centerLine());
    if (has("report")) parts.push(el("div", { style: "margin-top:10px" }, p.reportBtn, p.reportMsg));
    const win = el("button", { onclick: () => setWindow(state.window === "fullscreen" ? "window" : "fullscreen") });
    const row1 = el("div", { class: "power" });
    if (has("window")) row1.append(win);
    if (has("exit")) row1.append(el("button", { class: "primary", html: ICON.power + " " + t("exit"), onclick: exitOros }));
    const row2 = el("div", { class: "power" });
    if (has("power") && has("sleep")) row2.append(confirmButton(el("button", {}), t("sleep"), () => call({ cmd: "power.sleep" })));
    if (has("power")) {
      row2.append(confirmButton(el("button", {}), t("restart"), () => call({ cmd: "power.reboot" })),
        confirmButton(el("button", {}), t("shutdown"), () => call({ cmd: "power.off" })));
    }
    parts.push(row1, row2);
    panel.append(...parts);
    main = { range: p.range, mute: p.mute, soundRow: p.soundRow, noSound: p.noSound, battery: p.battery,
      light: p.light, screenBox: p.screenBox, win, portable: true,
      wifiText: p.wifiText, sw: p.sw, nets: p.nets, list: p.list };
    paintMain();
    if (has("update")) showUpdate(p.updateBox);
  }

  // Tor Browser in the panel: once it is there, it can be removed (each
  // user's own copy, with its bookmarks), which frees its space.
  async function showTorBox(box) {
    const st = await call({ cmd: "tor.status" });
    if (!st.ok || !st.installed || st.running) { box.replaceChildren(); return; }
    const msg = el("div", {});
    const b = el("button", { style: "width:100%", onclick: async () => {
      if (!confirm(t("torRemoveAsk"))) return;
      b.disabled = true;
      const r = await call({ cmd: "tor.remove" });
      b.disabled = false;
      if (r.ok) box.replaceChildren(el("h3", {}, t("torSection")), el("div", { class: "msg" }, t("torRemoved")));
      else msg.replaceChildren(el("div", { class: "msg err" }, t("error", { e: r.error })));
    } }, t("torRemove"));
    box.replaceChildren(el("h3", {}, t("torSection")), el("div", { class: "muted" }, t("torRemoveHint")),
      el("div", { class: "row" }, b), msg);
  }

  // Local AI for orOS's Assistant (oros-system ai): an open model that
  // runs on this computer, downloaded on request into the home folder.
  // Made for people who know nothing about AI models: one button installs
  // the model this computer's memory suits, the Assistant then uses it by
  // itself; other models, the graphics card and removing it wait under
  // "More choices".
  let aiTimer = null, aiBoxEl = null;
  const gb = (mb) => (mb / 1000).toLocaleString(lang(), { maximumFractionDigits: 1 });
  // Ollama's download, once: the host says how large it is here.
  const engineMB = () => aiLast.engineMB || 1500;
  async function aiInstallRun(model, fresh, msg, done) {
    const mb = ((aiLast.offer || []).find((m) => m.name === model) || {}).mb || 0;
    if (!confirm(t(fresh ? "aiAsk" : "aiAskModel", { s: gb(mb + (fresh ? engineMB() : 0)) }))) return false;
    const r = await call({ cmd: "ai.install", model });
    if (!r.ok) {
      const e = r.error === "no persistence" ? t("aiNoPersist") : r.error === "owner only" ? t("aiOwner") : t("aiError", { e: r.error });
      msg.replaceChildren(el("div", { class: "msg err" }, e));
      return false;
    }
    done();
    return true;
  }
  let aiLast = {};
  // Models by size for people who do not know their names: "Large (qwen3.5:9b)".
  const aiLabel = (st, name) => {
    const i = (st.offer || []).findIndex((m) => m.name === name);
    const word = t("aiSizes").split(",")[i];
    const m = (st.offer || [])[i] || {};
    return word ? word + " (" + name + ")" : m.by ? m.by + " (" + name + ")" : name;
  };
  async function showAIBox(box) {
    aiBoxEl = box;
    const st = await call({ cmd: "ai.status" });
    if (box !== aiBoxEl) return;
    if (!st.ok || (!st.available && !st.installed)) { box.replaceChildren(); return; }
    aiLast = st;
    aiAttr(st);
    const parts = [el("h3", { id: "oros-ai-section" }, t("ai")), el("div", { class: "muted" }, t("aiHint"))];
    const msg = el("div", {});
    const p = st.progress || {};
    if (st.running) {
      box.replaceChildren(...parts, el("div", { class: "msg" }, t("aiGetting", { p: p.percent || 0 })),
        el("div", { class: "muted" }, t("aiKeepUsing")));
      if (!aiTimer) aiTimer = poll(async () => {
        const s = await call({ cmd: "ai.status" });
        if (s.ok && s.running && aiBoxEl && aiBoxEl.isConnected) return showAIBox(aiBoxEl);
        clearInterval(aiTimer);
        aiTimer = null;
        if (aiBoxEl && aiBoxEl.isConnected) showAIBox(aiBoxEl);
        else aiAttr(s);
      }, 1500);
      return;
    }
    if (p.error) msg.replaceChildren(el("div", { class: "msg err" }, t("aiError", { e: p.error })));
    const have = st.models || [];
    const owner = !state.notOwner;
    const again = () => showAIBox(box);
    // The models not here yet, the recommended one selected.
    const sel = el("select", { "aria-label": t("aiModel") });
    for (const m of st.offer || []) {
      if (have.includes(m.name)) continue;
      const rec = m.name === st.recommended;
      // AI-LIST: a model this computer has too little memory for is shown, not offered.
      const fits = m.fits !== false;
      sel.append(el("option", { value: m.name, selected: rec, disabled: !fits },
        aiLabel(st, m.name) + " · " + gb(m.mb) + " GB" + (rec ? " · " + t("aiRec") : "") + (fits ? "" : " · " + t("aiNeedsMem", { g: m.minMemGiB }))));
    }

    if (!st.installed) {
      if (!owner) { box.replaceChildren(...parts, el("div", { class: "muted" }, t("aiOwner"))); return; }
      if (!st.persistent) { box.replaceChildren(...parts, el("div", { class: "msg err" }, t("aiNoPersist"))); return; }
      const rec = (st.offer || []).find((m) => m.name === st.recommended) || {};
      const go = el("button", { class: "primary", style: "width:100%", onclick: async () => {
        go.disabled = true;
        if (!(await aiInstallRun(sel.value || st.recommended, true, msg, again))) go.disabled = false;
      } }, t("aiInstall", { s: gb((rec.mb || 0) + engineMB()) }));
      sel.addEventListener("change", () => {
        const m = (st.offer || []).find((o) => o.name === sel.value) || {};
        go.textContent = t("aiInstall", { s: gb((m.mb || 0) + engineMB()) });
      });
      const more = el("details", { style: "margin-top:8px" }, el("summary", {}, t("aiMore")),
        el("div", { class: "muted", style: "margin:6px 0" }, t("aiModelHint")), sel);
      if (st.freeMB >= 0) more.append(el("div", { class: "muted" }, t("aiFree", { f: gb(st.freeMB) })));
      box.replaceChildren(...parts, el("div", { class: "row", style: "margin-top:8px" }, go), more, msg);
      return;
    }

    if (st.serving && have.length) parts.push(el("div", { class: "msg" }, t("aiReady")));
    else if (!st.serving) {
      const b = el("button", { onclick: async () => {
        b.disabled = true;
        const r = await call({ cmd: "ai.start" });
        if (!r.ok) msg.replaceChildren(el("div", { class: "msg err" }, t("error", { e: r.error })));
        else again();
      } }, t("aiStartBtn"));
      parts.push(el("div", { class: "row" }, el("span", { class: "grow muted" }, t("aiStopped")), b));
    } else if (owner && sel.options.length) {
      // Installed, but the model was removed: one button brings one back.
      const b = el("button", { class: "primary", style: "width:100%", onclick: async () => {
        b.disabled = true;
        if (!(await aiInstallRun(sel.value, false, msg, again))) b.disabled = false;
      } }, t("aiAdd"));
      parts.push(el("div", { class: "muted" }, t("aiNoModel")), sel, el("div", { class: "row", style: "margin-top:6px" }, b));
    }
    if (!owner) { box.replaceChildren(...parts, msg); return; }

    const more = el("details", { style: "margin-top:8px" }, el("summary", {}, t("aiMore")));
    if (have.length) more.append(el("div", { class: "muted", style: "margin-top:6px" }, t("aiModels", { m: have.map((m) => aiLabel(st, m)).join(", ") })));
    if (st.serving && have.length && sel.options.length) {
      const add = el("button", { onclick: async () => {
        add.disabled = true;
        if (!(await aiInstallRun(sel.value, false, msg, again))) add.disabled = false;
      } }, t("aiAdd"));
      more.append(el("div", { class: "muted", style: "margin:6px 0" }, t("aiModelHint")), sel, el("div", { class: "row", style: "margin-top:6px" }, add));
    }
    const gpu = el("input", { type: "checkbox", checked: st.gpu !== false, onchange: async () => {
      gpu.disabled = true;
      const r = await call({ cmd: "ai.gpu", on: gpu.checked });
      gpu.disabled = false;
      if (!r.ok) msg.replaceChildren(el("div", { class: "msg err" }, t("error", { e: r.error })));
    } });
    more.append(el("label", { class: "row", style: "margin-top:8px" }, gpu, el("span", { class: "grow" }, t("aiGPU"))),
      el("div", { class: "muted" }, t("aiGPUHint")));
    for (const m of have) {
      if (!(st.offer || []).some((o) => o.name === m)) continue;
      const b = el("button", { onclick: async () => {
        if (!confirm(t("aiForgetAsk", { m: aiLabel(st, m) }))) return;
        b.disabled = true;
        const r = await call({ cmd: "ai.forget", model: m });
        if (!r.ok) msg.replaceChildren(el("div", { class: "msg err" }, t("error", { e: r.error })));
        again();
      } }, t("aiForget", { m: aiLabel(st, m) }));
      more.append(el("div", { class: "row", style: "margin-top:6px" }, b));
    }
    const rm = el("button", { onclick: async () => {
      if (!confirm(t("aiRemoveAsk"))) return;
      rm.disabled = true;
      const r = await call({ cmd: "ai.remove" });
      if (r.ok) { await showAIBox(box); box.append(el("div", { class: "msg" }, t("aiRemoved"))); return; }
      rm.disabled = false;
      msg.replaceChildren(el("div", { class: "msg err" }, t("error", { e: r.error })));
    } }, t("aiRemove"));
    more.append(el("div", { class: "row", style: "margin-top:6px" }, rm));
    if (st.freeMB >= 0) more.append(el("div", { class: "muted" }, t("aiFree", { f: gb(st.freeMB) })));
    box.replaceChildren(...parts, more, msg);
  }

  // Software (orOS USB, oros-system soft.go): only the catalog's programs
  // and add-ons, one button each. Programs come from Flathub into the
  // stick and update by themselves; add-ons are one switch, Chromium
  // installs them. orOS's own (local AI, Claude, Tor, NVIDIA) keep their
  // own sections. The page opens this section with the DOM event
  // "oros-soft" ("open").
  // In the Software Center (SC-2) a shelf shows only its part: "games"
  // (the game stores and their settings) or "privacy" (Proton Mail Bridge
  // and the add-ons).
  let softTimer = null, softBoxEl = null, softSubs = {}, softOnly = "";
  const nameOf = (it) => (it.name && (it.name[lang()] || it.name.en)) || it.id;
  // EN-ONLY (beta.20 laptop test): a program without Greek menus says so.
  const enOnly = (it) => Array.isArray(it.langs) && it.langs.length > 0 && !it.langs.includes(lang()) && lang() !== "en";
  const enOnlyTag = (it) => el("span", { class: "c-tag" }, t("scEnOnly"));
  const softFailText = (r) => r.error === "no persistence" ? t("softNoPersist") : r.error === "owner only" ? t("softOwner")
    : r.error === "no space" ? t("softNoSpace", { s: gb(r.needMB || 0) }) + (r.freeMB > 0 ? " " + t("softFree", { f: gb(r.freeMB) }) : "")
    : t("softError", { e: r.error });
  // SIZE-1: before the question, oros-system asks Flathub for the real size
  // (with the runtimes it brings); a program that would fill the disk is
  // refused with the numbers. Offline, the catalog's size is shown.
  async function softAskInstall(it, key, fail, btn) {
    const old = btn ? btn.textContent : "";
    if (btn) { btn.disabled = true; btn.textContent = t("softSizing"); }
    const n = await call({ cmd: "soft.need", id: it.id });
    if (btn) { btn.disabled = false; btn.textContent = old; }
    if (n && n.ok && n.fits === false) {
      fail({ error: "no space", needMB: (n.needMB || 0) + (n.reserveMB || 0), freeMB: n.freeMB });
      return false;
    }
    const mb = n && n.ok && n.needMB > 0 ? n.needMB : (it.mb || 0);
    return confirm(t(key, { n: nameOf(it), s: gb(mb) }) + (enOnly(it) ? "\n\n" + t("scEnOnlyAsk") : ""));
  }
  async function showSoftBox(box, only) {
    softBoxEl = box;
    softOnly = only || "";
    const st = await call({ cmd: "soft.list" });
    if (box !== softBoxEl || !box.isConnected) return;
    if (!st.ok) { box.replaceChildren(); return; }
    const again = () => showSoftBox(box, only);
    const shelf = (i) => !only || (i.category || (i.section === "games" ? "games" : "privacy")) === only;
    // The sections below fill themselves a moment later. While something
    // installs this whole box is drawn again every 1.5 s: new empty
    // sections each time made the page jump up and down (beta.14 report,
    // 2026-12-16), so each keeps its element, and what it showed, until
    // its own answer comes.
    if (softSubs.box !== box) softSubs = { box };
    const sub = (k) => softSubs[k] || (softSubs[k] = el("div", {}));
    const parts = [el("div", { id: "oros-soft-section", class: "muted" }, t("softHint"))];
    const msg = el("div", {});
    const owner = st.owner !== false && !state.notOwner;
    const items = (st.items || []).filter(shelf);
    const p = st.progress || {};
    const busyItem = st.running ? items.find((i) => i.id === p.id) : null;
    if (st.running) {
      if (!softTimer) softTimer = poll(async () => {
        const s = await call({ cmd: "soft.list" });
        if (s.ok && s.running && softBoxEl && softBoxEl.isConnected) return showSoftBox(softBoxEl, softOnly);
        clearInterval(softTimer);
        softTimer = null;
        if (softBoxEl && softBoxEl.isConnected) showSoftBox(softBoxEl, softOnly);
      }, 1500);
    } else if (p.done && p.error) {
      msg.replaceChildren(el("div", { class: "msg err" }, softFailText(p)));
    }
    const fail = (r) => msg.replaceChildren(el("div", { class: "msg err" }, softFailText(r)));
    const progressLine = () => {
      const n = busyItem ? nameOf(busyItem) : "";
      const k = p.action === "remove" ? "softRemoving" : p.action === "update" ? "softUpdating" : "softGetting";
      return el("div", { class: "msg" }, t(k, { n, p: p.percent || 0 }));
    };

    const apps = items.filter((i) => i.kind === "flatpak");
    // Game stores first, then the other programs (Proton Mail Bridge).
    const groups = [["softGames", apps.filter((i) => i.section === "games")], ["softApps", apps.filter((i) => i.section !== "games")]];
    for (const [title, list] of groups) {
      if (!list.length) continue;
      parts.push(el("div", { style: "margin-top:8px;font-weight:600" }, t(title)));
      for (const it of list) {
        const info = el("div", { class: "grow" }, el("div", {}, nameOf(it)),
          el("div", { class: "muted" }, ((it.summary && (it.summary[lang()] || it.summary.en)) || "") + (it.installed ? "" : " · " + gb(it.mb || 0) + " GB")));
        let action = null;
        if (st.running && p.id === it.id) action = null;
        else if (it.installed) {
          action = el("button", { class: "primary", onclick: async () => {
            action.disabled = true;
            const ol = String(localStorage.getItem("oros-lang") || navigator.language || "en").slice(0, 2);
            const r = await call({ cmd: "soft.open", id: it.id, lang: ["en", "el"].includes(ol) ? ol : "en" });
            action.disabled = false;
            if (!r.ok) fail(r);
          } }, t("softOpen"));
        } else if (owner && st.persistent) {
          action = el("button", { disabled: !!st.running, onclick: async () => {
            if (!(await softAskInstall(it, "softAsk", fail, action))) return;
            action.disabled = true;
            const r = await call({ cmd: "soft.install", id: it.id });
            if (!r.ok) { action.disabled = false; fail(r); return; }
            again();
          } }, t("softInstall"));
        }
        parts.push(el("div", { class: "row", style: "margin-top:6px" }, info, action));
        if (st.running && p.id === it.id) parts.push(progressLine());
        if (it.installed && it.id === "ch.protonmail.protonmail-bridge") parts.push(el("div", { class: "muted" }, t("softBridgeHint")));
      }
    }
    if (st.running && p.action === "update" && p.id !== "ge-proton") parts.push(progressLine());
    if (apps.some((i) => i.id === "com.valvesoftware.Steam")) {
      const con = sub("con");
      parts.push(con);
      showConsole(con, owner, fail);
    }
    if (apps.some((i) => i.id === "com.valvesoftware.Steam" && i.installed)) {
      const pr = sub("proton");
      parts.push(pr);
      showProton(pr, owner, st, fail, again);
    }
    if (apps.some((i) => i.section === "games" && i.installed)) {
      const gt = sub("tools");
      parts.push(gt);
      showGameTools(gt, owner, fail);
    }
    if (apps.some((i) => i.section === "games") && st.persistent) {
      const lib = sub("lib");
      parts.push(lib);
      showGamesLib(lib, owner, msg, st.freeMB);
    }
    const ai = sub("appimage");
    parts.push(ai);
    showAppImages(ai);
    if (!st.persistent) parts.push(el("div", { class: "msg err" }, t("softNoPersist")));
    else if (!owner) parts.push(el("div", { class: "muted" }, t("softOwner")));

    const addons = items.filter((i) => i.kind === "addon");
    if (addons.length) {
      parts.push(el("div", { style: "margin-top:12px;font-weight:600" }, t("softAddons")));
      for (const it of addons) {
        const box2 = el("input", { type: "checkbox", checked: !!it.installed, disabled: !owner, "aria-label": nameOf(it), onchange: async () => {
          box2.disabled = true;
          const r = await call({ cmd: "soft.addon", id: it.id, on: box2.checked });
          box2.disabled = false;
          if (!r.ok) { box2.checked = !box2.checked; fail(r); }
        } });
        const info = el("div", { class: "grow" }, el("div", {}, nameOf(it)), el("div", { class: "muted" }, (it.summary && (it.summary[lang()] || it.summary.en)) || ""));
        // Chosen but not in the Internet window yet: say so, not just a tick.
        if (it.installed && it.present === false) info.append(el("div", { class: "muted" }, t("softAddonWaiting")));
        parts.push(el("label", { class: "row", style: "margin-top:6px" }, box2, info));
      }
      parts.push(el("div", { class: "muted", style: "margin-top:4px" }, t("softAddonHint")));
    }

    const installed = apps.filter((i) => i.installed);
    if (owner && st.persistent && !st.running && installed.length) {
      const more = el("details", { style: "margin-top:8px" }, el("summary", {}, t("softMore")));
      const up = el("button", { onclick: async () => {
        up.disabled = true;
        const r = await call({ cmd: "soft.update" });
        if (!r.ok) { up.disabled = false; fail(r); return; }
        again();
      } }, t("softUpdate"));
      more.append(el("div", { class: "row", style: "margin-top:6px" }, up));
      for (const it of installed) {
        const b = el("button", { onclick: async () => {
          if (!confirm(t("softRemoveAsk", { n: nameOf(it) }))) return;
          b.disabled = true;
          const r = await call({ cmd: "soft.remove", id: it.id });
          if (!r.ok) { b.disabled = false; fail(r); return; }
          again();
        } }, t("softRemove", { n: nameOf(it) }));
        more.append(el("div", { class: "row", style: "margin-top:6px" }, b));
      }
      if (st.freeMB >= 0) more.append(el("div", { class: "muted" }, t("softFree", { f: gb(st.freeMB) })));
      parts.push(more);
    }
    box.replaceChildren(...parts, msg);
  }
  // orOS's menu entry "Software Center" and Game Center send "oros-soft"
  // with "open" (the center's home) or a shelf's id.
  document.addEventListener("oros-soft", (e) => {
    const d = String(e.detail || "");
    if (d === "open") { if (centerShelves().length) openCenter("home"); return; }
    if (centerShelves().some((s) => s.id === d)) openCenter(d);
  });

  // Software Center (SC-2, Chris 2026-12-18 «dedicated software center
  // τύπου Ubuntu / Linux Mint», only what we chose; plan
  // https://claude.ai/artifact/Pi6GdnFwB3YDKYFrnoaH7Z). The programs and
  // tools that are not orOS itself left the System panel for a window of
  // their own: shelves on the left (a row on a narrow screen), cards, and
  // each shelf's own settings, drawn by the same show… functions as
  // before. A program whose job an orOS app does names that app first
  // (catalog "oros"), with Open while orOS says it opens apps on the event
  // "oros-app-open" (data-oros-app-open on <html>; detail: the app's id).
  // On orOS Portable only the shelves its launcher offers show.
  const SHELVES = [
    { id: "games", show: () => !portable() },
    { id: "sound", show: () => !portable() },
    { id: "ai", show: () => has("ai") || has("claude") },
    { id: "privacy", show: () => !portable() || has("tor") },
    { id: "drivers", show: () => !portable() },
    { id: "dev", show: () => !portable() },
    { id: "tools", show: () => !portable() || has("tools") },   // Portable on Windows: winget (oros-portable tools.go)
    { id: "languages", show: () => has("dicts") },   // LANG-DL Λ5: orOS's languages, kept on this disk
  ];
  const centerShelves = () => SHELVES.filter((s) => s.show());
  const textOf = (o) => (o && (o[lang()] || o.en)) || "";
  let centerItems = [], shelfNow = "home";
  function openCenter(shelf) {
    if (host) close();
    host = el("div", { id: "oros-system-panel" });
    root = host.attachShadow({ mode: "open" });
    root.append(el("style", {}, CSS));
    panel = el("div", { class: "panel center", role: "dialog", "aria-modal": "true", "aria-label": t("sc") });
    root.append(panel);
    document.body.append(host);
    document.addEventListener("keydown", onKey, true);
    document.addEventListener("mousedown", onOutside, true);
    view = "center";
    renderCenter(shelf || "home");
  }
  async function renderCenter(shelf) {
    shelfNow = shelf;
    const st = portable() && !has("tools") ? { ok: false } : await call({ cmd: "soft.list" });
    if (!panel || view !== "center" || shelfNow !== shelf) return;
    const shelves = centerShelves();
    centerItems = st.ok ? (st.items || []).filter((i) => shelves.some((s) => s.id === i.category)) : [];
    const nav = el("nav", { class: "c-nav", "aria-label": t("scShelves") });
    const navBtn = (id, label) => el("button", { type: "button", "aria-current": id === shelf ? "page" : false,
      onclick: () => renderCenter(id) }, label);
    nav.append(navBtn("home", t("scHome")));
    if (centerItems.length) nav.append(navBtn("installed", t("scInstalled")));
    for (const s of shelves) nav.append(navBtn(s.id, t("scShelf_" + s.id)));
    const area = el("div", { class: "c-main" });
    const head = el("div", { class: "c-head" }, el("h2", {}, t("sc")),
      el("button", { type: "button", "aria-label": t("scClose"), title: t("scClose"), onclick: close }, "\u2715"));
    panel.replaceChildren(head, el("div", { class: "c-body" }, nav, area));
    if (shelf === "home") centerHome(area, shelves);
    else if (shelf === "installed") centerInstalled(area);
    else centerShelf(area, shelf);
    const cur = nav.querySelector("[aria-current]");
    if (cur) cur.scrollIntoView({ block: "nearest", inline: "nearest" });
  }
  function centerCard(it) {
    const tags = el("div", { class: "c-tags" });
    if (it.installed) tags.append(el("span", { class: "c-tag on" }, t("scInstalledTag")));
    else if (it.mb) tags.append(el("span", { class: "c-tag" }, t("scSize", { s: gb(it.mb) })));
    if (enOnly(it)) tags.append(enOnlyTag(it));
    // Short licences only on the card; the long ones (Wine + yabridge)
    // would fill it.
    if (it.licence && String(it.licence).length <= 20) tags.append(el("span", { class: "c-tag" }, String(it.licence)));
    const card = el("button", { type: "button", class: "card", onclick: () => renderCenter(it.category) },
      el("div", { class: "c-name" }, nameOf(it)), el("div", { class: "muted c-sum" }, textOf(it.summary)));
    const oros = (it.oros || []).map((o) => textOf(o.name)).filter(Boolean);
    if (oros.length) card.append(el("div", { class: "c-oros" }, t("scInOros", { a: oros.join(", ") })));
    const used = toolApps(it);
    if (used.length) card.append(el("div", { class: "muted" }, t("toolUsedIn", { a: used.join(", ") })));
    card.append(tags);
    return card;
  }
  function centerHome(area, shelves) {
    area.append(el("div", { class: "muted" }, t("scHint")));
    const tiles = el("div", { class: "tiles" });
    for (const s of shelves) {
      tiles.append(el("button", { type: "button", class: "tile", onclick: () => renderCenter(s.id) },
        el("div", { class: "c-name" }, t("scShelf_" + s.id)), el("div", { class: "muted" }, t("scAbout_" + s.id))));
    }
    area.append(tiles);
    if (!centerItems.length) return;
    const cards = el("div", { class: "cards" });
    for (const it of centerItems) cards.append(centerCard(it));
    area.append(el("h3", {}, t("scAll")), cards);
  }
  function centerInstalled(area) {
    const list = centerItems.filter((i) => i.installed);
    area.append(el("h3", { class: "c-title" }, t("scInstalled")));
    if (!list.length) { area.append(el("div", { class: "muted" }, t("scNoneInstalled"))); return; }
    const cards = el("div", { class: "cards" });
    for (const it of list) cards.append(centerCard(it));
    area.append(cards);
  }
  function centerShelf(area, id) {
    area.append(el("h3", { class: "c-title" }, t("scShelf_" + id)), el("div", { class: "muted" }, t("scAbout_" + id)));
    // orOS's own apps that do the same job, once each, before anything
    // to install.
    const firsts = new Map();
    for (const it of centerItems) {
      if (it.category !== id) continue;
      for (const o of it.oros || []) if (o && o.app && !firsts.has(o.app)) firsts.set(o.app, o);
    }
    if (firsts.size) {
      const box = el("div", { class: "c-first" }, el("div", { class: "c-name" }, t("scFirst")), el("div", { class: "muted" }, t("scFirstHint")));
      const canOpen = document.documentElement.getAttribute("data-oros-app-open") === "1";
      for (const o of firsts.values()) {
        const name = textOf(o.name);
        const row = el("div", { class: "row", style: "margin-top:6px" }, el("span", { class: "grow" }, name));
        if (canOpen) {
          row.append(el("button", { type: "button", class: "primary", onclick: () => {
            close();
            document.dispatchEvent(new CustomEvent("oros-app-open", { detail: String(o.app) }));
          } }, t("scOpenOros", { a: name })));
        }
        box.append(row);
      }
      area.append(box);
    }
    const parts = [];
    const box = () => { const d = el("div", {}); parts.push(d); return d; };
    if (id === "games") showSoftBox(box(), "games");
    if (id === "sound") { showWinplug(box()); showReaper(box()); }
    if (id === "ai") { if (has("ai")) showAIBox(box()); if (has("claude")) showClaudeBox(box()); }
    if (id === "privacy") {
      if (has("tor")) {
        const tor = centerItems.find((i) => i.id === "tor");
        box().append(el("h3", {}, "Tor Browser"), el("div", { class: "muted" }, tor ? textOf(tor.summary) : t("torTitle")),
          el("div", { class: "row", style: "margin-top:6px" }, el("button", { type: "button", class: "primary",
            onclick: () => { close(); openTor(); } }, t("scTorOpen"))));
        showTorBox(box());
      }
      if (!portable()) showSoftBox(box(), "privacy");
    }
    if (id === "drivers") showGPUBox(box());
    if (id === "dev") showDev(box());
    if (id === "tools") showToolsBox(box());
    if (id === "languages") showLangsBox(box());
    area.append(...parts);
  }
  // Languages (orOS LANG-DL Λ5): what orOS adds for a language (spell
  // checking, keyboard, reading voice, text recognition, translation) is
  // chosen in orOS's Settings › Language & search and kept on this disk,
  // so it works without internet. Here: the way there, and the browser
  // dictionaries this disk holds for those languages.
  async function showLangsBox(box) {
    const canOpen = document.documentElement.getAttribute("data-oros-app-open") === "1";
    const row = el("div", { class: "row", style: "margin-top:6px" });
    if (canOpen) {
      row.append(el("button", { type: "button", class: "primary", onclick: () => {
        close();
        const at = document.documentElement.getAttribute("data-oros-app-open-at") === "1";
        document.dispatchEvent(new CustomEvent("oros-app-open", { detail: at ? "settings/language" : "settings" }));
      } }, t("langsOpen")));
    }
    const list = el("div", { class: "muted", style: "margin-top:8px" });
    box.append(el("h3", {}, t("langsTitle")), el("div", { class: "muted" }, t("langsHint")), row, list);
    const r = await call({ cmd: "dicts.list" });
    if (!box.isConnected || !r || !r.ok) return;
    let names = r.have || [];
    try {
      const dn = new Intl.DisplayNames([lang()], { type: "language" });
      names = names.map((c) => dn.of(c) || c);
    } catch (err) { /* codes as they are */ }
    list.textContent = names.length ? t("langsHave", { a: names.join(", ") }) : t("langsNone");
  }

  // Tools (SC-4, Chris 2026-12-21, study proposal 10 «Ναι, με κλειστή
  // λίστα»; oros-system tools.go): programs orOS's apps call through orOS
  // Bridge. Each says which apps use it, its licence, and opens its guide
  // in orOS's Help (event "oros-help-open" with "t/<guide>", while orOS
  // says it takes it: data-oros-help-open on <html>). Tools the image
  // carries are simply there; the others install into the home folder
  // through the same soft.* commands as the programs.
  const toolApps = (it) => [...new Set((it.usedBy || []).map((u) => textOf(u.name)).filter(Boolean))];
  async function showToolsBox(box) {
    const st = await call({ cmd: "soft.list" });
    if (!st.ok || !box.isConnected) return;
    const again = () => { if (box.isConnected) showToolsBox(box); };
    const owner = st.owner !== false && !state.notOwner;
    const p = st.progress || {};
    const msg = el("div", {});
    const fail = (r) => msg.replaceChildren(el("div", { class: "msg err" }, softFailText(r)));
    if (st.running) setTimeout(again, 1500);
    else if (p.done && p.error && (st.items || []).some((i) => i.kind === "tool" && i.id === p.id)) {
      msg.replaceChildren(el("div", { class: "msg err" }, softFailText(p)));
    }
    const go = (cmd, it) => async (ev) => {
      const b = ev.currentTarget;
      if (cmd === "soft.install" && !it.installed && !(await softAskInstall(it, "toolAsk", fail, b))) return;
      if (cmd === "soft.remove" && !confirm(t("toolRemoveAsk", { n: nameOf(it) }))) return;
      b.disabled = true;
      const r = await call({ cmd, id: it.id });
      if (!r.ok) { b.disabled = false; fail(r); return; }
      again();
    };
    const canGuide = document.documentElement.getAttribute("data-oros-help-open") === "1";
    const parts = [el("div", { class: "muted" }, t("toolsHint"))];
    for (const it of (st.items || []).filter((i) => i.kind === "tool")) {
      const info = el("div", { class: "grow" }, el("div", { style: "font-weight:600" }, nameOf(it)), el("div", { class: "muted" }, textOf(it.summary)));
      const used = toolApps(it);
      if (used.length) info.append(el("div", { class: "muted" }, t("toolUsedIn", { a: used.join(", ") })));
      if (it.extra) {
        const oros = (it.oros || []).map((o) => textOf(o.name)).filter(Boolean);
        if (oros.length) info.append(el("div", { class: "c-oros" }, t("scInOros", { a: oros.join(", ") })));
        info.append(el("div", { class: "muted" }, t("toolExtra")));
      }
      const tags = el("div", { class: "c-tags" });
      if (it.via === "image") tags.append(el("span", { class: "c-tag on" }, t("toolBuiltIn")));
      else if (it.installed) tags.append(el("span", { class: "c-tag on" }, t("scInstalledTag") + (it.version ? " " + it.version : "")));
      else if (it.mb) tags.append(el("span", { class: "c-tag" }, t("scSize", { s: gb(it.mb) })));
      if (enOnly(it)) tags.append(enOnlyTag(it));
      if (it.licence) tags.append(el("span", { class: "c-tag" }, String(it.licence)));
      info.append(tags);
      if (it.outdated) info.append(el("div", { class: "muted" }, t("toolOutdated")));
      const acts = el("div", { class: "row", style: "margin-top:6px;flex-wrap:wrap" });
      const busy = st.running && p.id === it.id;
      if (it.via !== "image" && owner && st.persistent && !busy) {
        if (!it.installed) acts.append(el("button", { class: "primary", disabled: !!st.running, onclick: go("soft.install", it) }, t("toolInstall")));
        else {
          if (it.outdated) acts.append(el("button", { disabled: !!st.running, onclick: go("soft.update", it) }, t("toolUpdate")));
          acts.append(el("button", { disabled: !!st.running, onclick: go("soft.remove", it) }, t("toolRemove")));
        }
      }
      if (canGuide && it.guide) {
        acts.append(el("button", { onclick: () => {
          close();
          document.dispatchEvent(new CustomEvent("oros-help-open", { detail: "t/" + String(it.guide) }));
        } }, t("toolGuide")));
      }
      parts.push(el("div", { style: "margin-top:12px" }, info, acts));
      if (busy) {
        const k = p.action === "remove" ? "softRemoving" : p.action === "update" ? "softUpdating" : "softGetting";
        parts.push(el("div", { class: "msg" }, t(k, { n: nameOf(it), p: p.percent || 0 })));
      }
    }
    if (!st.persistent) parts.push(el("div", { class: "msg err" }, t("softNoPersist")));
    else if (!owner) parts.push(el("div", { class: "muted" }, t("softOwner")));
    box.replaceChildren(...parts, msg);
  }

  // The System panel's one line in their place.
  const centerLine = () => el("div", { style: "margin-top:14px" },
    el("button", { style: "width:100%", onclick: (e) => { e.stopPropagation(); openCenter("home"); } }, t("scOpen")),
    el("div", { class: "muted", style: "margin-top:4px" }, t("scLine")));

  // GE-Proton (oros-system proton.go): one button brings the newest into
  // Steam under one fixed name; the owner may let it come by itself.
  async function showProton(box, owner, st, fail, again) {
    const g = await call({ cmd: "proton.status" });
    if (!g.ok || !box.isConnected) return;
    const p = st.progress || {};
    const parts = [el("div", { style: "margin-top:12px;font-weight:600" }, t("proton")), el("div", { class: "muted" }, t("protonHint"))];
    if (!g.steam) {
      parts.push(el("div", { class: "muted" }, t("protonNoSteam")));
      box.replaceChildren(...parts);
      return;
    }
    const mine = p.id === "ge-proton";
    parts.push(el("div", { style: "margin-top:6px" }, g.version ? t("protonHave", { v: g.version }) : t("protonNone")));
    if (st.running && mine) parts.push(el("div", { class: "msg" }, t("protonGetting", { p: p.percent || 0 })));
    else if (mine && p.done && !p.error && g.version) parts.push(el("div", { class: "msg" }, t("protonDone")));
    if (owner && st.persistent) {
      const go = el("button", { class: g.version ? "" : "primary", disabled: !!st.running, onclick: async () => {
        if (!g.version && !confirm(t("protonAsk"))) return;
        go.disabled = true;
        const r = await call({ cmd: "proton.update" });
        if (!r.ok) { go.disabled = false; fail(r); return; }
        again();
      } }, g.version ? t("protonUpdate") : t("protonInstall"));
      parts.push(el("div", { class: "row", style: "margin-top:6px" }, go));
      const auto = el("input", { type: "checkbox", checked: !!g.auto, onchange: async () => {
        auto.disabled = true;
        const r = await call({ cmd: "proton.auto", on: auto.checked });
        auto.disabled = false;
        if (!r.ok) { auto.checked = !auto.checked; fail(r); }
      } });
      parts.push(el("label", { class: "row", style: "margin-top:6px" }, auto,
        el("div", { class: "grow" }, el("div", {}, t("protonAuto")), el("div", { class: "muted" }, t("protonAutoHint")))));
      if (g.version && !st.running) {
        const rm = el("button", { onclick: async () => {
          if (!confirm(t("protonRemoveAsk"))) return;
          rm.disabled = true;
          const r = await call({ cmd: "proton.remove" });
          if (!r.ok) { rm.disabled = false; fail(r); return; }
          again();
        } }, t("protonRemove"));
        parts.push(el("details", { style: "margin-top:6px" }, el("summary", {}, t("softMore")), el("div", { class: "row", style: "margin-top:6px" }, rm)));
      }
    }
    box.replaceChildren(...parts);
  }

  // Console mode (oros-system console.go): Steam's Big Picture in place of
  // orOS until Steam ends; the owner can make the computer start in it.
  async function showConsole(box, owner, fail) {
    const c = await call({ cmd: "console.status" });
    if (!c.ok || !box.isConnected) return;
    const parts = [el("div", { style: "margin-top:12px;font-weight:600" }, t("console"))];
    if (!c.steam) {
      parts.push(el("div", { class: "muted" }, t("consoleNoSteam")));
      box.replaceChildren(...parts);
      return;
    }
    parts.push(el("div", { class: "muted" }, t("consoleHint")));
    const go = el("button", { class: "primary", onclick: async () => {
      go.disabled = true;
      const r = await call({ cmd: "console.start" });
      if (!r.ok) { go.disabled = false; fail(r); }
    } }, t("consoleStart"));
    parts.push(el("div", { class: "row", style: "margin-top:6px" }, go));
    const boot = el("input", { type: "checkbox", checked: !!c.boot, disabled: !owner, onchange: async () => {
      boot.disabled = true;
      const r = await call({ cmd: "console.boot", on: boot.checked });
      boot.disabled = false;
      if (!r.ok) { boot.checked = !boot.checked; fail(r); }
    } });
    parts.push(el("label", { class: "row", style: "margin-top:6px" }, boot, el("div", { class: "grow" }, t("consoleBoot"))));
    box.replaceChildren(...parts);
  }

  // MangoHud and gamescope for the Flatpak games (oros-system gametools.go).
  async function showGameTools(box, owner, fail) {
    const g = await call({ cmd: "games.tools" });
    if (!g.ok || !box.isConnected || !g.apps) return;
    const parts = [el("div", { style: "margin-top:12px;font-weight:600" }, t("gt")),
      el("div", { class: "muted", style: "font-size:12px" }, t("gtHint"))];
    if (g.running) {
      parts.push(el("div", { class: "msg" }, t("gtRunning", { p: (g.progress || {}).percent || 0 })));
      const timer = poll(async () => {
        if (!box.isConnected) { clearInterval(timer); return; }
        const r = await call({ cmd: "games.tools" });
        if (r.ok && r.running) return;
        clearInterval(timer);
        showGameTools(box, owner, fail);
      }, 2000);
    } else if (!g.installed) {
      if (g.last && g.last.error) parts.push(el("div", { class: "msg err" }, t("error", { e: g.last.error })));
      const go = el("button", { disabled: !owner, onclick: async () => {
        go.disabled = true;
        const r = await call({ cmd: "games.toolsInstall" });
        if (!r.ok) { go.disabled = false; fail(r); return; }
        showGameTools(box, owner, fail);
      } }, t("gtInstall"));
      parts.push(el("div", { class: "row", style: "margin-top:6px" }, go));
    } else {
      parts.push(el("div", { class: "muted" }, t("gtReady")));
      const ov = el("input", { type: "checkbox", checked: !!g.overlay, onchange: async () => {
        ov.disabled = true;
        const r = await call({ cmd: "games.overlay", on: ov.checked });
        ov.disabled = false;
        if (!r.ok) { ov.checked = !ov.checked; fail(r); }
      } });
      parts.push(el("label", { class: "row", style: "margin-top:6px" }, ov, el("div", { class: "grow" }, t("gtOverlay"))));
    }
    box.replaceChildren(...parts);
  }

  // The game library on another disk (oros-system gamesdisk.go).
  async function showGamesLib(box, owner, msg, freeMB) {
    const g = await call({ cmd: "games.disk" });
    if (!g.ok || !box.isConnected) return;
    const diskName = (d) => (d.label || d.model || d.path) + " · " + gb(Math.round((d.size || 0) / 1e6)) + " GB";
    const parts = [el("div", { style: "margin-top:12px;font-weight:600" }, t("gamesLib"))];
    const set = async (path, b) => {
      b.disabled = true;
      const r = await call({ cmd: "games.diskSet", disk: path });
      if (!r.ok) { b.disabled = false; msg.replaceChildren(el("div", { class: "msg err" }, t("softError", { e: r.error }))); return; }
      showGamesLib(box, owner, msg, freeMB);
    };
    const chosen = g.chosen;
    if (chosen) {
      const d = (g.disks || []).find((x) => x.uuid === chosen.uuid);
      const name = d ? diskName(d) : (chosen.label || chosen.uuid);
      parts.push(el("div", { class: g.open ? "msg" : "muted" }, g.open ? t("gamesLibOn", { d: name, p: g.path }) : t("gamesLibAway", { d: name })));
      if (owner) {
        const off = el("button", { onclick: () => set("", off) }, t("gamesLibOff"));
        parts.push(el("div", { class: "row", style: "margin-top:6px" }, off));
      }
    } else {
      const ok = (g.disks || []).filter((d) => !d.why);
      // No second disk is the usual case: games then go on the orOS disk
      // itself, which is fine; only more room needs another one (a
      // computer whose only disk is orOS read "No disk here can hold
      // games", beta.14 report).
      if (!ok.length) {
        parts.push(el("div", { class: "muted" }, freeMB >= 0 ? t("gamesLibHere", { f: gb(freeMB) }) : t("gamesLibHereNoFree")));
        parts.push(el("div", { class: "muted", style: "margin-top:4px" }, t("gamesLibNone")));
      } else parts.push(el("div", { class: "muted" }, t("gamesLibHint")));
      if (ok.length && owner) {
        for (const d of ok) {
          const b = el("button", { onclick: () => { if (confirm(t("gamesLibAsk", { d: diskName(d) }))) set(d.path, b); } }, t("gamesLibUse"));
          parts.push(el("div", { class: "row", style: "margin-top:6px" }, el("span", { class: "grow" }, diskName(d) + " · " + d.fstype), b));
        }
      }
    }
    box.replaceChildren(...parts);
  }

  // Low latency for Studio (orOS USB, oros-system audio.go): PipeWire's
  // buffer for every program and the processor at full speed at once, the
  // kernel's options from the next start.
  async function showAudio(box) {
    const a = await call({ cmd: "audio.get" });
    if (!a.ok || !box.isConnected) { box.replaceChildren(); return; }
    const msg = el("div", {});
    const rate = a.rate || 48000;
    const sw = el("input", { type: "checkbox", checked: !!a.low });
    const buf = el("select", { "aria-label": t("lowLatBuf"), disabled: !a.low });
    for (const n of a.quantums || []) {
      buf.append(el("option", { value: String(n), selected: n === a.quantum }, t("lowLatMs", { n, ms: (n / rate * 1000).toFixed(1) })));
    }
    const save = async () => {
      sw.disabled = buf.disabled = true;
      const r = await call({ cmd: "audio.set", on: sw.checked, value: Number(buf.value) });
      sw.disabled = false;
      buf.disabled = !sw.checked;
      if (!r.ok) { msg.replaceChildren(el("div", { class: "msg err" }, t("error", { e: r.error }))); return; }
      if (r.restart) {
        msg.replaceChildren(el("div", { class: "msg" }, t("lowLatRestart")),
          el("div", { class: "row" }, el("button", { onclick: () => call({ cmd: "power.reboot" }) }, t("lowLatRestartNow"))));
      } else msg.replaceChildren();
      if (r.kernelError || r.quantumError) msg.append(el("div", { class: "msg err" }, t("error", { e: r.kernelError || r.quantumError })));
    };
    sw.addEventListener("change", save);
    buf.addEventListener("change", save);
    box.replaceChildren(
      el("label", { class: "row", style: "margin-top:8px" }, sw, el("span", { class: "grow" }, t("lowLat"))),
      el("div", { class: "row" }, el("span", { class: "grow muted" }, t("lowLatBuf")), buf),
      el("div", { class: "muted" }, t("lowLatHint")),
      ...(a.low && a.kernel ? [el("div", { class: "muted" }, t("lowLatKernel"))] : []),
      msg);
  }

  // Graphics card (orOS USB, oros-system gpu.go, nvidia.go): the cards,
  // games on a laptop's strong card, and NVIDIA's own driver with the one
  // step Secure Boot needs (the code for the blue screen).
  let nvTimer = null, gpuBoxEl = null;
  async function showGPUBox(box) {
    gpuBoxEl = box;
    const [g, nv] = await Promise.all([call({ cmd: "gpu.status" }), call({ cmd: "nvidia.status" })]);
    if (box !== gpuBoxEl || !box.isConnected) return;
    if (!g.ok) { box.replaceChildren(); return; }
    const again = () => showGPUBox(box);
    const owner = !state.notOwner;
    const msg = el("div", {});
    const parts = [el("h3", { id: "oros-gpu-section" }, t("gpu"))];
    for (const c of g.cards || []) {
      parts.push(el("div", { class: "muted" }, (c.name || c.vendor) + (c.driver ? " · " + c.driver : "")));
    }
    if (g.hybrid) {
      const off = el("input", { type: "checkbox", checked: g.offload !== false, disabled: !owner, onchange: async () => {
        off.disabled = true;
        const r = await call({ cmd: "gpu.offload", on: off.checked });
        off.disabled = false;
        if (!r.ok) msg.replaceChildren(el("div", { class: "msg err" }, t("error", { e: r.error })));
      } });
      parts.push(el("label", { class: "row", style: "margin-top:8px" }, off, el("span", { class: "grow" }, t("gpuOffload"))),
        el("div", { class: "muted" }, t("gpuOffloadHint")));
    }
    if (nv.ok && nv.available) {
      const prog = await call({ cmd: "nvidia.progress" });
      if (box !== gpuBoxEl) return;
      const pr = prog.progress || {};
      const mb = Math.round((nv.size || 0) / 1e6);
      if (prog.running) {
        parts.push(el("div", { class: "msg" }, t("nvGetting", { p: pr.percent || 0 })));
        if (!nvTimer) nvTimer = poll(async () => {
          const s = await call({ cmd: "nvidia.progress" });
          if (s.ok && s.running && gpuBoxEl && gpuBoxEl.isConnected) return;
          clearInterval(nvTimer);
          nvTimer = null;
          if (gpuBoxEl && gpuBoxEl.isConnected) showGPUBox(gpuBoxEl);
        }, 1500);
      } else {
        if (pr.error) msg.replaceChildren(el("div", { class: "msg err" }, t("error", { e: pr.error })));
        if (nv.loaded) parts.push(el("div", { class: "msg" }, t("nvOn", { v: nv.driver })));
        else if (nv.unsupported && !nv.card) parts.push(el("div", { class: "muted", style: "margin-top:6px" }, t("nvOld")));
        else if (nv.installed) {
          if (nv.mok === "pending") {
            parts.push(el("div", { class: "msg" }, t("nvMok")),
              el("div", { style: "font-size:22px;letter-spacing:3px;font-weight:700;margin:6px 0" }, t("nvMokCode", { c: String(nv.code || "") })));
          } else if (nv.why) {
            parts.push(el("div", { class: "msg err" }, t("nvNotLoaded", { w: nv.why })));
          } else {
            parts.push(el("div", { class: "msg" }, t("nvRestart")));
          }
          parts.push(el("div", { class: "row" }, el("button", { class: "primary", onclick: () => call({ cmd: "power.reboot" }) }, t("nvRestartNow"))));
        } else if (nv.card) {
          if (nv.hung) parts.push(el("div", { class: "msg err" }, t("nvHung")));
          if (nv.needsUpdate) parts.push(el("div", { class: "muted" }, t("nvUpdate")));
          parts.push(el("div", { class: "muted", style: "margin-top:6px" }, t("nvHint")));
          if (!nv.canInstall) parts.push(el("div", { class: "msg err" }, t("nvNoPersist")));
          else if (owner) {
            const go = el("button", { class: "primary", style: "width:100%", onclick: async () => {
              if (!confirm(t(nv.secureBoot ? "nvAskSB" : "nvAsk", { s: mb }))) return;
              go.disabled = true;
              const r = await call({ cmd: "nvidia.install" });
              if (!r.ok) { go.disabled = false; msg.replaceChildren(el("div", { class: "msg err" }, t("error", { e: r.error }))); return; }
              again();
            } }, t("nvInstall", { s: mb }));
            parts.push(el("div", { class: "row", style: "margin-top:8px" }, go));
          }
        }
        if (owner && (nv.installed || nv.loaded)) {
          const rm = el("button", { onclick: async () => {
            if (!confirm(t("nvRemoveAsk"))) return;
            rm.disabled = true;
            const r = await call({ cmd: "nvidia.remove" });
            if (!r.ok) { rm.disabled = false; msg.replaceChildren(el("div", { class: "msg err" }, t("error", { e: r.error }))); return; }
            setTimeout(again, 1500);
          } }, t("nvRemove"));
          parts.push(el("details", { style: "margin-top:8px" }, el("summary", {}, t("softMore")), el("div", { class: "row", style: "margin-top:6px" }, rm)));
        }
      }
    }
    if (parts.length === 1) { box.replaceChildren(); return; }
    box.replaceChildren(...parts, msg);
  }

  // orOS's Assistant reads the local AI's state from the page:
  // data-oros-sys-ai is "ready" (Ollama answers and has a model), "off"
  // (installed, not answering), "none" (can be installed); with "ready",
  // data-oros-sys-ai-url is Ollama's address and data-oros-sys-ai-models
  // its models, separated by spaces. An installed Ollama that is not
  // running is started once. The page asks with the DOM event "oros-ai":
  // "open" opens this panel at the Local AI section, "install" also asks
  // to install it there, "status" answers with
  // "oros-ai-status" (detail: the same state as a JSON string).
  let aiStarted = false;
  function aiAttr(st) {
    const d = document.documentElement;
    if (!has("ai") || !st || !st.ok || (!st.available && !st.installed)) {
      d.removeAttribute("data-oros-sys-ai");
      d.removeAttribute("data-oros-sys-ai-url");
      d.removeAttribute("data-oros-sys-ai-models");
      return;
    }
    const models = (st.models || []).filter((m) => /^[\w.:/-]+$/.test(m));
    const v = st.serving && models.length ? "ready" : st.installed ? "off" : "none";
    d.setAttribute("data-oros-sys-ai", v);
    if (v === "ready") {
      d.setAttribute("data-oros-sys-ai-url", String(st.address || ""));
      d.setAttribute("data-oros-sys-ai-models", models.join(" "));
    } else {
      d.removeAttribute("data-oros-sys-ai-url");
      d.removeAttribute("data-oros-sys-ai-models");
    }
    if (v === "off" && !st.running && !aiStarted) {
      aiStarted = true;
      call({ cmd: "ai.start" }).then(aiRefresh);
    }
  }
  const aiRefresh = () => has("ai") ? call({ cmd: "ai.status" }).then((st) => { aiAttr(st); return st; }) : Promise.resolve(null);
  // Updates from orOS: its "Check for updates" (shortcut, command bar,
  // Settings) fires "oros-sys-update" while data-oros-sys-update is set;
  // the panel opens at System update and checks at once.
  document.addEventListener("oros-sys-update", async () => {
    if (!host) open();
    const find = () => root && root.getElementById("oros-update-section");
    for (let i = 0; i < 40 && !(find() && find().querySelector("button")); i++) await new Promise((r) => setTimeout(r, 100));
    const box = find();
    if (!box) return;
    box.scrollIntoView({ block: "center" });
    const check = box.querySelector("button");
    if (check && !check.classList.contains("primary")) check.click();
  });

  // Screen lock with Windows Hello or a fingerprint (orOS lock.js, LK-BIO):
  // the page asks with "oros-bio" {n, op, kid, text} and gets "oros-bio-done"
  // {n, ok, …} back. Only the four bio commands pass; the host does the
  // check and keeps the secret (oros-portable lockbio.go, oros-system
  // lockbio.go). Strings both ways, as for the problem report.
  let bioBusy = false;
  document.addEventListener("oros-bio", async (ev) => {
    let q = null;
    try { q = JSON.parse(String(ev.detail)); } catch (e) { q = null; }
    const n = q && typeof q.n === "string" && /^[0-9a-f]{32}$/.test(q.n) ? q.n : "";
    const answer = (r) => document.dispatchEvent(new CustomEvent("oros-bio-done", { detail: JSON.stringify(Object.assign({ n }, r)) }));
    if (!n || !/^(state|seal|open|clear)$/.test(String(q.op))) { answer({ ok: false, error: "bad" }); return; }
    if (!has("bio")) { answer({ ok: false, error: "no-hw" }); return; }
    const slow = q.op === "seal" || q.op === "open";
    if (slow && bioBusy) { answer({ ok: false, error: "busy" }); return; }
    const msg = { cmd: "bio." + q.op };
    if (q.op !== "state") msg.kid = String(q.kid || "").slice(0, 24);
    if (slow) msg.text = String(q.text || "").slice(0, 80);
    if (slow) bioBusy = true;
    const r = await call(msg);
    if (slow) bioBusy = false;
    if (!r || !r.ok) { answer({ ok: false, error: String((r && r.error) || "failed").slice(0, 20) }); return; }
    answer({ ok: true, can: String(r.can || ""), kind: String(r.kind || ""),
      kids: Array.isArray(r.kids) ? r.kids.map(String).slice(0, 16) : [], d: typeof r.d === "string" ? r.d : "" });
  });

  document.addEventListener("oros-ai", async (e) => {
    if (e.detail === "open" || e.detail === "install") {
      if (!has("ai")) return;
      if (!host || view !== "center" || shelfNow !== "ai") openCenter("ai");
      const find = () => root && root.getElementById("oros-ai-section");
      for (let i = 0; i < 40 && !find(); i++) await new Promise((r) => setTimeout(r, 100));
      if (find()) find().scrollIntoView({ block: "start" });
      // "install": the Assistant's "Install local AI" button goes straight
      // to the question that starts it (the recommended model).
      const go = e.detail === "install" && find() && find().parentElement.querySelector("button.primary");
      if (go) go.click();
      return;
    }
    if (e.detail === "status") {
      const st = await aiRefresh();
      const out = st && st.ok ? { ok: true, state: document.documentElement.getAttribute("data-oros-sys-ai") || "",
        url: String(st.address || ""), models: (st.models || []).map(String), recommended: String(st.recommended || ""),
        running: !!st.running } : { ok: false };
      document.dispatchEvent(new CustomEvent("oros-ai-status", { detail: JSON.stringify(out) }));
    }
  });

  // Claude desktop (CLAUDE-1; oros-system claude.go, oros-portable): Anthropic's
  // app, downloaded from Anthropic only when the person asks and checked
  // against Anthropic's signature. orOS's Settings › Connected services ›
  // Claude reads its state from the page: data-oros-sys-claude is "ready"
  // (installed), "busy" (downloading), "none" (can be installed) or
  // "cannot", with data-oros-sys-claude-why "persist" (no persistence
  // partition), "os" (not for this computer), "net" or "fail" (the last
  // try failed). The page asks with the DOM event "oros-claude":
  // "install" (asks first), "open", "remove", "status".
  let claudeSt = null, claudeErr = "", claudeTimer = null, claudeBoxEl = null, claudeAsking = false;
  function claudeAttr(st) {
    const d = document.documentElement;
    if (!has("claude") || !st || !st.ok) {
      d.removeAttribute("data-oros-sys-claude");
      d.removeAttribute("data-oros-sys-claude-why");
      return;
    }
    const err = (st.progress && st.progress.error) || claudeErr;
    let v, why = "";
    if (st.running) v = "busy";
    else if (st.installed) v = "ready";
    else if (st.supported === false) { v = "cannot"; why = "os"; }
    else if (st.persistent === false) { v = "cannot"; why = "persist"; }
    else {
      v = "none";
      if (err) why = /^net:/.test(err) ? "net" : /^os:/.test(err) ? "os" : "fail";
    }
    d.setAttribute("data-oros-sys-claude", v);
    if (why) d.setAttribute("data-oros-sys-claude-why", why);
    else d.removeAttribute("data-oros-sys-claude-why");
  }
  async function claudeRefresh() {
    if (!has("claude")) { claudeAttr(null); return null; }
    const st = await call({ cmd: "claude.status" });
    claudeSt = st;
    claudeAttr(st);
    if (claudeBoxEl && claudeBoxEl.isConnected) paintClaudeBox(claudeBoxEl);
    clearTimeout(claudeTimer);
    if (st && st.ok && st.running) claudeTimer = setTimeout(claudeRefresh, 1500);
    return st;
  }
  async function claudeInstall() {
    if (claudeAsking) return;
    const st = await claudeRefresh();
    if (!st || !st.ok || st.running || st.supported === false || st.persistent === false) return;
    claudeAsking = true;
    const yes = confirm(t("claudeAsk"));
    claudeAsking = false;
    if (!yes) return;
    claudeErr = "";
    const r = await call({ cmd: "claude.install" });
    if (!r.ok) claudeErr = String(r.error || "error");
    claudeRefresh();
  }
  async function claudeRemove() {
    if (!confirm(t("claudeRemoveAsk"))) return;
    const r = await call({ cmd: "claude.remove" });
    claudeErr = r.ok ? "" : String(r.error || "error");
    await claudeRefresh();
  }
  function showClaudeBox(box) {
    claudeBoxEl = box;
    paintClaudeBox(box);
    claudeRefresh();
  }
  function paintClaudeBox(box) {
    const st = claudeSt;
    if (!st || !st.ok) { box.replaceChildren(); return; }
    const parts = [el("h3", {}, t("claudeSection"))];
    const err = (st.progress && st.progress.error) || claudeErr;
    if (st.running) {
      const pct = (st.progress && st.progress.percent) || 0;
      const bar = el("div", { class: "bar" }, el("div", { style: "width:" + Math.max(0, Math.min(100, pct)) + "%" }));
      parts.push(el("div", { class: "muted" }, t("claudeGetting", { p: pct })), bar);
    } else if (st.installed) {
      parts.push(el("div", { class: "muted" }, t("claudeVersion", { v: String(st.version || "") })),
        el("div", { class: "row" }, el("button", { class: "primary", onclick: () => call({ cmd: "claude.open" }) }, t("claudeOpen")),
          el("button", { onclick: claudeInstall }, t("claudeNewer"))),
        el("div", { class: "row", style: "margin-top:6px" }, el("button", { onclick: claudeRemove }, t("claudeRemove"))));
    } else if (st.supported === false) {
      parts.push(el("div", { class: "muted" }, t("claudeNoOS")));
    } else if (st.persistent === false) {
      parts.push(el("div", { class: "muted" }, t("claudeNoPersist")));
    } else {
      parts.push(el("div", { class: "muted" }, t("claudeHint")),
        el("div", { class: "row" }, el("button", { style: "width:100%", onclick: claudeInstall }, t("claudeInstall"))));
    }
    if (err && !st.running) parts.push(el("div", { class: "msg err" }, t("claudeError", { e: String(err).replace(/^(net|os): /, "") })));
    box.replaceChildren(...parts);
  }
  document.addEventListener("oros-claude", (e) => {
    if (!has("claude")) return;
    if (e.detail === "install") claudeInstall();
    else if (e.detail === "open") call({ cmd: "claude.open" }).then((r) => { if (!r.ok) { claudeErr = String(r.error || "error"); claudeRefresh(); } });
    else if (e.detail === "remove") call({ cmd: "claude.remove" }).then((r) => { claudeErr = r.ok ? "" : String(r.error || "error"); claudeRefresh(); });
    else if (e.detail === "status") claudeRefresh();
  });

  // AppImage programs from Downloads or the Desktop (oros-system
  // appimage.go): a click asks once per file, then starts it.
  async function showAppImages(box) {
    const st = await call({ cmd: "appimage.list" });
    if (!box.isConnected) return;
    if (!st.ok) { box.replaceChildren(); return; }
    const files = st.files || [];
    const msg = el("div", {});
    const parts = [el("div", { style: "margin-top:12px;font-weight:600" }, t("aimgSection")), el("div", { class: "muted" }, files.length ? t("aimgHint") : t("aimgNone"))];
    let ok = [];
    try { ok = JSON.parse(localStorage.getItem("oros-appimage-ok") || "[]"); } catch (e) { ok = []; }
    for (const f of files) {
      const b = el("button", { onclick: async () => {
        if (!ok.includes(f.path)) {
          if (!confirm(t("aimgAsk", { n: f.name }))) return;
          ok.push(f.path);
          localStorage.setItem("oros-appimage-ok", JSON.stringify(ok.slice(-100)));
        }
        b.disabled = true;
        msg.replaceChildren();
        const ol = String(localStorage.getItem("oros-lang") || navigator.language || "en").slice(0, 2);
        const r = await call({ cmd: "appimage.open", path: f.path, lang: ["en", "el"].includes(ol) ? ol : "en" });
        b.disabled = false;
        if (!r.ok) msg.replaceChildren(el("div", { class: "msg err" }, t("error", { e: r.error })));
      } }, t("softOpen"));
      parts.push(el("div", { class: "row", style: "margin-top:4px" }, el("span", { class: "grow" }, f.name + " · " + f.mb + " MB"), b));
    }
    parts.push(msg);
    box.replaceChildren(...parts);
  }

  // Windows plugins for Studio (oros-system winplug.go): Wine and yabridge
  // in one click, then a plugin's installer or file from Downloads.
  let wpTimer = null, wpBoxEl = null, wpMsg = "";
  async function showWinplug(box) {
    wpBoxEl = box;
    const st = await call({ cmd: "winplug.status" });
    if (box !== wpBoxEl || !box.isConnected) return;
    if (!st.ok) { box.replaceChildren(); return; }
    const again = () => showWinplug(box);
    const owner = !state.notOwner;
    const p = st.progress || {};
    const parts = [el("h3", { id: "oros-winplug-section" }, t("wpSection"))];
    const msg = el("div", {});
    const fail = (r) => msg.replaceChildren(el("div", { class: "msg err" }, t("error", { e: r.error })));
    if (st.running) {
      const pct = p.percent || 0;
      parts.push(el("div", { class: "muted" }, st.installed ? t("wpAdding") : t("wpGetting", { p: pct })),
        el("div", { class: "bar" }, el("div", { style: "width:" + Math.max(0, Math.min(100, pct)) + "%" })));
      if (!wpTimer) wpTimer = poll(async () => {
        const s2 = await call({ cmd: "winplug.status" });
        if (s2.ok && s2.running && wpBoxEl && wpBoxEl.isConnected) return;
        clearInterval(wpTimer);
        wpTimer = null;
        wpMsg = s2.ok && s2.installed && !(s2.progress && s2.progress.error) ? "wpDone" : "";
        if (wpBoxEl && wpBoxEl.isConnected) showWinplug(wpBoxEl);
      }, 1500);
    } else if (!st.installed) {
      parts.push(el("div", { class: "muted" }, t("wpHint")));
      if (!st.persistent) parts.push(el("div", { class: "msg err" }, t("wpNoPersist")));
      else if (owner) {
        const go = el("button", { style: "width:100%", onclick: async () => {
          go.disabled = true;
          const r = await call({ cmd: "winplug.install" });
          if (!r.ok) { go.disabled = false; fail(r); return; }
          again();
        } }, t("wpInstall", { s: st.mb || 400 }));
        parts.push(el("div", { class: "row" }, go));
      }
    } else {
      parts.push(el("div", { class: "muted" }, t("wpVersion", { v: String(st.version || "") })));
      const plugins = st.plugins || [];
      parts.push(el("div", { style: "margin-top:6px" }, plugins.length ? t("wpPlugins", { n: plugins.join(", ") }) : t("wpNone")));
      parts.push(el("div", { style: "margin-top:8px;font-weight:600" }, t("wpFiles")));
      const files = st.files || [];
      if (!files.length) parts.push(el("div", { class: "muted" }, t("wpNoFiles")));
      for (const f of files) {
        const b = el("button", { onclick: async () => {
          b.disabled = true;
          wpMsg = "";
          const r = await call({ cmd: "winplug.add", path: f.path });
          if (!r.ok) { b.disabled = false; fail(r); return; }
          again();
        } }, t("wpAdd"));
        parts.push(el("div", { class: "row", style: "margin-top:4px" }, el("span", { class: "grow" }, f.name), b));
      }
      if (wpMsg) parts.push(el("div", { class: "msg" }, t(wpMsg)));
      if (owner) {
        const rm = el("button", { onclick: async () => {
          if (!confirm(t("wpRemoveAsk"))) return;
          rm.disabled = true;
          const r = await call({ cmd: "winplug.remove" });
          if (!r.ok) { rm.disabled = false; fail(r); return; }
          again();
        } }, t("wpRemove"));
        parts.push(el("details", { style: "margin-top:8px" }, el("summary", {}, t("softMore")), el("div", { class: "row", style: "margin-top:6px" }, rm)));
      }
    }
    if (p.error && !st.running) parts.push(el("div", { class: "msg err" }, t("error", { e: String(p.error) })));
    parts.push(msg);
    box.replaceChildren(...parts);
  }

  // REAPER in one click (oros-system reaper.go): the program from
  // reaper.fm and NULL JSFX in its Effects; Studio stays the main place.
  let rpTimer = null, rpBoxEl = null;
  async function showReaper(box) {
    rpBoxEl = box;
    const st = await call({ cmd: "reaper.status" });
    if (box !== rpBoxEl || !box.isConnected) return;
    if (!st.ok) { box.replaceChildren(); return; }
    const again = () => showReaper(box);
    const owner = !state.notOwner;
    const p = st.progress || {};
    const parts = [el("h3", { id: "oros-reaper-section" }, "REAPER")];
    const msg = el("div", {});
    const fail = (r) => msg.replaceChildren(el("div", { class: "msg err" }, t("error", { e: r.error })));
    const fetch = async (b) => {
      b.disabled = true;
      const r = await call({ cmd: "reaper.install" });
      if (!r.ok) { b.disabled = false; fail(r); return; }
      again();
    };
    if (st.running) {
      const pct = p.percent || 0;
      parts.push(el("div", { class: "muted" }, t("rpGetting", { p: pct })),
        el("div", { class: "bar" }, el("div", { style: "width:" + Math.max(0, Math.min(100, pct)) + "%" })));
      if (!rpTimer) rpTimer = poll(async () => {
        const s2 = await call({ cmd: "reaper.status" });
        if (s2.ok && s2.running && rpBoxEl && rpBoxEl.isConnected) return;
        clearInterval(rpTimer);
        rpTimer = null;
        if (rpBoxEl && rpBoxEl.isConnected) showReaper(rpBoxEl);
      }, 1500);
    } else if (!st.installed) {
      parts.push(el("div", { class: "muted" }, t("rpHint")));
      if (!st.persistent) parts.push(el("div", { class: "msg err" }, t("wpNoPersist")));
      else if (owner) {
        const go = el("button", { style: "width:100%", onclick: () => fetch(go) }, t("rpInstall", { s: st.mb || 250 }));
        parts.push(el("div", { class: "row" }, go));
      }
    } else {
      parts.push(el("div", { class: "muted" }, t("rpVersion", { v: String(st.version || ""), n: String(st.nullJSFX || "–") })));
      const open = el("button", { class: "primary", style: "width:100%", onclick: async () => {
        const r = await call({ cmd: "reaper.open" });
        if (!r.ok) fail(r);
      } }, t("rpOpen"));
      parts.push(el("div", { class: "row", style: "margin-top:6px" }, open));
      if (owner) {
        const up = el("button", { onclick: () => fetch(up) }, t("rpUpdate"));
        const rm = el("button", { onclick: async () => {
          if (!confirm(t("rpRemoveAsk"))) return;
          rm.disabled = true;
          const r = await call({ cmd: "reaper.remove" });
          if (!r.ok) { rm.disabled = false; fail(r); return; }
          again();
        } }, t("rpRemove"));
        parts.push(el("details", { style: "margin-top:8px" }, el("summary", {}, t("softMore")),
          el("div", { class: "muted", style: "margin-top:6px" }, t("rpHint")),
          el("div", { class: "row", style: "margin-top:6px" }, up, rm)));
      }
    }
    if (p.error && !st.running) parts.push(el("div", { class: "msg err" }, t("error", { e: String(p.error) })));
    parts.push(msg);
    box.replaceChildren(...parts);
  }

  // orOS Drive on the stick (oros-system drive.go): its own settings page
  // does the sign-in, the folders and the orOS disk at ~/orOS.
  async function showDrive(box) {
    const st = await call({ cmd: "drive.status" });
    if (!box.isConnected) return;
    if (!st.ok || !st.installed) { box.replaceChildren(); return; }
    const msg = el("div", {});
    const v = String(st.version || "");
    const parts = [el("h3", { id: "oros-drive-section" }, "orOS Drive"), el("div", { class: "muted" }, t("drHint"))];
    if (!st.persistent) parts.push(el("div", { class: "msg err" }, t("wpNoPersist")));
    else {
      if (st.setUp) parts.push(el("div", { style: "margin-top:6px" }, t(st.running ? "drRunning" : "drStopped", { v })));
      if (st.disk) parts.push(el("div", { class: "muted" }, t("drDisk", { p: String(st.disk) })));
      if (st.sharedName && st.name) {
        // DEV-ID: set up before each stick had its own name; never
        // renamed without the person's yes (drivename.go).
        const n = String(st.name);
        parts.push(el("div", { class: "msg" }, t("drShared", { n })));
        const rb = el("button", { style: "width:100%", onclick: async () => {
          if (!confirm(t("drRenameAsk", { n }))) return;
          rb.disabled = true;
          const r = await call({ cmd: "drive.rename" });
          if (!r.ok) { rb.disabled = false; msg.replaceChildren(el("div", { class: "msg err" }, t("error", { e: r.error }))); return; }
          msg.replaceChildren(el("div", { class: "msg" }, t("drRenamed", { n: String(r.name || n) })));
          setTimeout(() => showDrive(box), 3000);
        } }, t("drRename", { n }));
        parts.push(el("div", { class: "row", style: "margin-top:6px" }, rb));
      }
      const b = el("button", { style: "width:100%", onclick: async () => {
        b.disabled = true;
        const r = await call({ cmd: "drive.open" });
        b.disabled = false;
        if (!r.ok) msg.replaceChildren(el("div", { class: "msg err" }, t("error", { e: r.error })));
        else setTimeout(() => showDrive(box), 3000);
      } }, t(st.setUp ? "drOpen" : "drSetUp"));
      parts.push(el("div", { class: "row", style: "margin-top:6px" }, b));
    }
    parts.push(msg);
    box.replaceChildren(...parts);
  }

  // Disks: the home folder's usual folders (Documents, Downloads,
  // Pictures, Music, Videos, Desktop), the computer's own disks and USB
  // sticks. Opening one
  // mounts it read-only and shows it in the Internet window. The list
  // follows sticks being plugged in while the panel is open.
  function showDisks(box) {
    const list = el("div", {});
    const msg = el("div", {});
    // orOS with "This computer" in Files (4.x, wave 3 of the computer files
    // plan) marks the page; disks then open there instead of the Internet
    // window.
    const inFiles = () => document.documentElement.getAttribute("data-oros-computer-files") === "1";
    box.replaceChildren(list, msg, el("div", { class: "muted", style: "font-size:12px;margin-top:4px" }, t(inFiles() ? "disksHintFiles" : "disksHint")),
      el("div", { class: "muted", style: "font-size:12px" }, t("phoneHint")));
    const gb = (n) => { const g = n / 1e9; return (g < 10 ? g.toFixed(1) : Math.round(g)) + " GB"; };
    const row = (icon, title, sub, ...buttons) => el("div", { class: "disk" }, el("span", { html: icon }),
      el("div", { class: "name" }, el("div", {}, title), sub ? el("div", { class: "muted", style: "font-size:12px" }, sub) : null), ...buttons);
    const act = async (cmd, path) => {
      msg.replaceChildren();
      const files = cmd === "disks.open" && inFiles();
      const r = await call({ cmd: files ? "disks.mount" : cmd, disk: path });
      if (!r.ok) msg.replaceChildren(el("div", { class: "msg err" }, t("error", { e: r.error })));
      else if (files && r.mount) {
        // orOS Files opens this place ("/home/..." or "/disks/<name>").
        const hf = /^home:(\w+)$/.exec(path);
        const at = r.mount.startsWith("/media/oros/") ? "/disks/" + r.mount.slice(12) : "/home/" + (hf ? hf[1] : "Downloads");
        document.dispatchEvent(new CustomEvent("oros-files-open", { detail: at }));
      }
      last = "";
      load();
    };
    let last = "";
    async function load() {
      if (!box.isConnected) { clearInterval(timer); return; }
      // not while orOS is out of sight (another window in front)
      if (document.hidden && last) return;
      const r = await call({ cmd: "disks.list" });
      const key = JSON.stringify(r);
      if (key === last) return;
      last = key;
      const rows = ["Documents", "Downloads", "Pictures", "Music", "Videos", "Desktop"].map((f) =>
        row(ICON.folder, t("hf" + f), "", el("button", { onclick: () => act("disks.open", "home:" + f) }, t("diskOpen"))));
      if (!r.ok) rows.push(el("div", { class: "msg err" }, t("error", { e: r.error })));
      for (const v of (r.volumes || [])) {
        if (v.phone) {
          // An Android phone (MTP, phones.go): no size, opens like a stick.
          const pb = [el("button", { onclick: () => act("disks.open", v.path) }, t("diskOpen"))];
          if (v.mount) pb.push(el("button", { onclick: () => act("disks.close", v.path) }, t("diskClose")));
          rows.push(row(ICON.usb, v.label || t("diskPhone"), [t("diskPhone"), v.model].filter(Boolean).join(" · "), ...pb));
          continue;
        }
        const where = v.usb ? t("diskUsb") : t("diskInternal");
        const title = v.label || v.model || v.path.replace("/dev/", "");
        const sub = [where, title === v.model ? "" : v.model, gb(v.size), v.fstype.toUpperCase(), v.readonly ? t("diskReadOnly") : ""].filter(Boolean).join(" · ");
        const buttons = [el("button", { onclick: () => act("disks.open", v.path) }, t("diskOpen"))];
        if (v.mount) buttons.push(el("button", { onclick: () => act("disks.close", v.path) }, t("diskClose")));
        rows.push(row(v.usb ? ICON.usb : ICON.drive, title, sub, ...buttons));
      }
      if (r.ok && !(r.volumes || []).length) rows.push(el("div", { class: "muted" }, t("diskNone")));
      list.replaceChildren(...rows);
    }
    const timer = setInterval(load, 4000);
    load();
  }

  // Time zone: kept on the stick, copied when orOS is installed. The clock
  // itself comes from the internet (NTP).
  async function showTime(box, forInstall) {
    const r = await call({ cmd: "time.get" });
    if (!r.ok) { box.replaceChildren(el("div", { class: "msg err" }, t("error", { e: r.error }))); return; }
    const sel = el("select", { "aria-label": t("timeZone") });
    for (const z of r.zones || []) sel.append(el("option", { value: z, selected: z === r.zone }, z.replace(/_/g, " ")));
    const msg = el("div", {});
    sel.addEventListener("change", async () => {
      msg.replaceChildren();
      const s = await call({ cmd: "time.zone", zone: sel.value });
      if (!s.ok) msg.replaceChildren(el("div", { class: "msg err" }, t("error", { e: s.error })));
    });
    box.replaceChildren(el("div", { class: forInstall ? "" : "muted", style: "margin-bottom:4px" }, forInstall ? t("timeZoneInstall") : t("timeZone")), sel, msg);
    if (!forInstall) box.append(el("div", { class: "muted", style: "font-size:12px;margin-top:4px" }, r.synced ? t("timeSynced") : t("timeNotSynced")));
  }

  // Bluetooth: paired devices with connect / disconnect / forget, and a
  // search that pairs new ones (showing the code a keyboard asks for).
  // Hidden on computers without Bluetooth.
  // bt.power's errors: "bt-hard" is the computer's own wireless key or
  // switch (rfkill.go), which only the person can turn back on.
  function btError(e) { return e === "bt-hard" ? t("btHard") : t("error", { e }); }
  async function showBluetooth(box) {
    const r = await call({ cmd: "bt.list" });
    if (!box.isConnected) return;
    if (!r.ok || !r.present) { box.replaceChildren(); return; }
    const msg = el("div", {});
    const err = (e) => msg.replaceChildren(el("div", { class: "msg err" }, t("error", { e })));
    const sw = el("button", { class: "switch" + (r.powered ? " on" : ""), "aria-label": t("bt"), "aria-pressed": r.powered ? "true" : "false",
      onclick: async () => {
        sw.disabled = true;
        const s = await call({ cmd: "bt.power", on: !r.powered });
        sw.disabled = false;
        // An error stays on screen: drawing the panel again would wipe it.
        if (!s.ok) { err(btError(s.error)); return; }
        showBluetooth(box);
      } });
    const head = el("div", { class: "row" }, el("h3", { class: "grow" }, t("bt")), sw);
    if (!r.powered) {
      box.replaceChildren(head, el("div", { class: "muted" }, r.blocked === "hard" ? t("btHard") : t("btOff")), msg);
      return;
    }
    const act = async (cmd, mac) => {
      msg.replaceChildren(el("div", { class: "muted" }, "…"));
      const s = await call({ cmd, mac });
      if (!s.ok) { err(s.error); return; }
      msg.replaceChildren();
      showBluetooth(box);
    };
    const rows = (r.devices || []).map((d) => el("div", { class: "disk" },
      el("div", { class: "name" }, el("div", {}, d.name), d.connected ? el("div", { class: "muted", style: "font-size:12px" }, t("btConnected")) : null),
      el("button", { onclick: () => act(d.connected ? "bt.disconnect" : "bt.connect", d.mac) }, d.connected ? t("btDisconnect") : t("btConnect")),
      el("button", { onclick: () => act("bt.forget", d.mac) }, t("btForget"))));
    if (!rows.length) rows.push(el("div", { class: "muted" }, t("btNoPaired")));
    const found = el("div", {});
    // BT-VIS: while finding, the computer is visible too and a pairing the
    // phone starts waits here for a yes (btvisible.go).
    const incoming = el("div", {});
    const visible = async () => {
      const v = await call({ cmd: "bt.visible" });
      if (!v.ok) return;
      const note = el("div", { class: "muted", style: "font-size:12px" }, t("btVisibleNow", { n: v.name || "orOS" }));
      incoming.replaceChildren(note);
      let shown = "", paired = null;
      const timer = poll(async () => {
        if (!incoming.isConnected || Date.now() / 1000 > v.until + 60) { clearInterval(timer); return; }
        const a = await call({ cmd: "bt.ask" });
        if (!a.ok) return;
        if (paired === null) paired = a.paired || "";
        if (a.paired && a.paired !== paired) { clearInterval(timer); showBluetooth(box); return; }
        const ask = a.ask;
        if (!ask) {
          if (shown) { shown = ""; incoming.replaceChildren(a.visible ? note : ""); }
          if (!a.visible) clearInterval(timer);
          return;
        }
        if (ask.id === shown) return;
        shown = ask.id;
        const answer = (yes) => { incoming.replaceChildren(el("div", { class: "muted" }, "…")); call({ cmd: "bt.answer", id: ask.id, on: yes }); };
        incoming.replaceChildren(el("div", { class: "msg" },
          el("div", {}, ask.passkey ? t("btAskCode", { d: ask.name, k: ask.passkey }) : t("btAskPlain", { d: ask.name })),
          el("div", { class: "row", style: "margin-top:6px" },
            el("button", { class: "primary", onclick: () => answer(true) }, t("btPair")),
            el("button", { onclick: () => answer(false) }, t("btRefuse")))));
      }, 1500);
    };
    const find = el("button", { onclick: async () => {
      find.disabled = true;
      visible();
      found.replaceChildren(el("div", { class: "muted" }, t("btSearching")));
      const s = await call({ cmd: "bt.scan" });
      find.disabled = false;
      if (!s.ok) { found.replaceChildren(); err(s.error); return; }
      const list = (s.devices || []).map((d) => el("div", { class: "disk" }, el("div", { class: "name" }, el("div", {}, d.name)),
        el("button", { class: "primary", onclick: () => pair(d) }, t("btPair"))));
      found.replaceChildren(...(list.length ? list : [el("div", { class: "muted" }, t("btNone"))]));
    } }, t("btFind"));
    const pair = async (d) => {
      const status = el("div", { class: "msg" }, t("btPairing") + " " + d.name);
      found.replaceChildren(status);
      const s = await call({ cmd: "bt.pair", mac: d.mac });
      if (!s.ok) { found.replaceChildren(); err(s.error); return; }
      const started = Date.now();
      const timer = poll(async () => {
        if (!box.isConnected || Date.now() - started > 90000) { clearInterval(timer); return; }
        const p = await call({ cmd: "bt.pairStatus" });
        if (p.passkey && !p.done) status.textContent = t("btPasskey", { k: p.passkey });
        if (!p.done) return;
        clearInterval(timer);
        found.replaceChildren();
        if (p.error) { err(p.error); return; }
        act("bt.connect", d.mac);
      }, 1000);
    };
    box.replaceChildren(head, ...rows, el("div", { class: "row", style: "margin-top:6px" }, find), incoming, found, msg);
  }

  // Card readers (smartcard.go, K4): shown only when one is plugged in;
  // the card itself is used by the browser (p11-kit in its certificates).
  function showCards(box) {
    let last = "";
    async function load() {
      if (!box.isConnected) { clearInterval(timer); return; }
      // not while orOS is out of sight (another window in front)
      if (document.hidden && last) return;
      const r = await call({ cmd: "smartcard.list" });
      const key = JSON.stringify(r);
      if (key === last) return;
      last = key;
      const rs = (r.ok && r.readers) || [];
      if (!rs.length) { box.replaceChildren(); return; }
      box.replaceChildren(el("h3", {}, t("cards")),
        ...rs.map((c) => el("div", { class: "disk" }, el("div", { class: "name" }, el("div", {}, c.name),
          el("div", { class: "muted", style: "font-size:12px" }, c.card ? t("cardIn") : t("cardOut"))))),
        el("div", { class: "muted", style: "font-size:12px;margin-top:4px" }, t("cardHint")));
    }
    const timer = setInterval(load, 5000);
    load();
  }

  // Firmware (firmware.go, K4, owner only): checked when asked, one device
  // at a time after a yes; signed LVFS firmware only.
  // Home backup (backup.go, K6): to a mounted disk, and back through a
  // restart (the files move into place before orOS starts).
  // File automations (TIDY-1, oros-system tidy.go): every job off until
  // turned on here; the run itself is oros-tidy.timer's.
  async function showTidy(box) {
    const msg = el("div", {});
    const paint = async (note) => {
      const r = await call({ cmd: "tidy.get" });
      if (!box.isConnected) return;
      if (!r.ok) { box.replaceChildren(el("div", { class: "msg err" }, t("error", { e: r.error }))); return; }
      const jobs = r.jobs || {};
      const rows = [];
      const read = {};
      for (const id of r.order || []) {
        const j = jobs[id] || {};
        const on = { v: !!j.on };
        const sw = el("button", { type: "button", class: "switch" + (on.v ? " on" : ""), "aria-label": t("td_" + id), "aria-pressed": on.v ? "true" : "false",
          onclick: () => { on.v = !on.v; sw.classList.toggle("on", on.v); sw.setAttribute("aria-pressed", on.v ? "true" : "false"); } });
        const extra = [];
        let get = () => ({ on: on.v });
        if (id === "receipts") {
          const inp = el("input", { type: "text", "aria-label": t("tdWords"), placeholder: t("tdWords"), style: "width:100%" });
          inp.value = (j.words || []).join(", ");
          extra.push(inp);
          get = () => ({ on: on.v, words: inp.value.split(",").map((w) => w.trim()).filter(Boolean) });
        }
        if (id === "archive") {
          const inp = el("input", { type: "number", min: "7", max: "3650", "aria-label": t("tdDays"), style: "width:90px" });
          inp.value = String(j.days || 90);
          extra.push(el("label", { class: "muted", style: "font-size:12px" }, t("tdDays") + " "), inp);
          get = () => ({ on: on.v, days: Number(inp.value) || 90 });
        }
        if (id === "renders") {
          const inp = el("input", { type: "text", "aria-label": t("tdFrom"), placeholder: t("tdFrom"), style: "width:100%" });
          inp.value = j.from || "";
          extra.push(inp);
          get = () => ({ on: on.v, from: inp.value.trim() });
        }
        read[id] = () => get();
        rows.push(el("div", { style: "margin:8px 0" },
          el("div", { class: "row" }, el("span", { class: "grow" }, t("td_" + id)), sw),
          el("div", { class: "muted", style: "font-size:12px" }, t("td_" + id + "Hint")),
          ...(extra.length ? [el("div", { class: "row", style: "margin-top:4px" }, ...extra)] : [])));
      }
      const save = el("button", { type: "button", class: "primary", onclick: async () => {
        const tidy = {};
        for (const id in read) tidy[id] = read[id]();
        save.disabled = true;
        const s = await call({ cmd: "tidy.set", tidy, lang: lang() });
        save.disabled = false;
        if (!s.ok) { msg.replaceChildren(el("div", { class: "msg err" }, s.error === "no-folder" ? t("tdNoFolder") : t("error", { e: s.error }))); return; }
        paint(t("tdSaved"));
      } }, t("tdSave"));
      const now = el("button", { type: "button", onclick: async () => {
        now.disabled = true;
        await call({ cmd: "tidy.now" });
        paint();
      } }, t("tdNow"));
      const log = (r.log || []).slice().reverse();
      box.replaceChildren(
        el("div", { class: "muted", style: "font-size:12px" }, t("tdHint")),
        ...rows,
        el("div", { class: "row", style: "margin-top:6px" }, save, now),
        msg,
        el("div", { class: "muted", style: "margin-top:6px" }, t("tdLog")),
        log.length ? el("div", { style: "font-size:12px;white-space:pre-wrap;max-height:120px;overflow:auto" }, log.join("\n"))
          : el("div", { class: "muted", style: "font-size:12px" }, t("tdNone")));
      msg.replaceChildren(...(note ? [el("div", { class: "msg" }, note)] : []));
    };
    paint();
  }
  async function showBackup(box) {
    const msg = el("div", {});
    const err = (e) => msg.replaceChildren(el("div", { class: "msg err" }, e === "no-room" ? t("bkNoRoom") : t("error", { e })));
    const mb = (n) => n >= 1e9 ? (n / 1e9).toFixed(1) + " GB" : Math.max(1, Math.round(n / 1e6)) + " MB";
    const followWin = () => {
      const timer = poll(async () => {
        if (!box.isConnected) { clearInterval(timer); return; }
        const r = await call({ cmd: "winmove.status" });
        const p = r.progress || {};
        if (r.running) { msg.replaceChildren(el("div", { class: "msg" }, t("wmRunning", { p: p.percent || 0 }))); return; }
        clearInterval(timer);
        if (p.error) { err(p.error); return; }
        const [c, sk] = String(p.version || "0/0").split("/");
        msg.replaceChildren(el("div", { class: "msg" }, t("wmDone", { c }) + (Number(sk) ? " " + t("wmSkipped", { s: sk }) : "")));
      }, 1500);
    };
    const follow = (restore) => {
      const timer = poll(async () => {
        if (!box.isConnected) { clearInterval(timer); return; }
        const r = await call({ cmd: "backup.status" });
        const p = r.progress || {};
        if (r.running) { msg.replaceChildren(el("div", { class: "msg" }, t(restore ? "bkUnpack" : "bkRunning", { p: p.percent || 0 }))); return; }
        clearInterval(timer);
        if (p.error) { err(p.error); return; }
        if (restore) {
          msg.replaceChildren(el("div", { class: "msg" }, t("bkReady")));
          setTimeout(() => call({ cmd: "session.restart" }), 2500);
        } else { msg.replaceChildren(el("div", { class: "msg" }, t("bkDone"))); paint(); }
      }, 1500);
    };
    const start = async (cmd, dir) => {
      msg.replaceChildren();
      const r = await call({ cmd, dir });
      if (!r.ok) { err(r.error); return; }
      follow(cmd === "backup.restore");
    };
    const paint = async () => {
      const r = await call({ cmd: "backup.list" });
      if (!r.ok || !box.isConnected) return;
      const parts = [];
      if (!r.disks.length) parts.push(el("div", { class: "muted" }, t("bkNoDisk")));
      for (const d of r.disks) parts.push(el("div", { class: "row", style: "margin:4px 0" },
        el("button", { onclick: () => start("backup.start", d) }, t("bkTo", { d: d.split("/").pop() }))));
      if (r.backups.length) parts.push(el("div", { class: "muted", style: "margin-top:6px" }, t("bkOld")));
      for (const b of r.backups) {
        const when = new Date(b.made).toLocaleString(lang() === "el" ? "el-GR" : "en-GB", { dateStyle: "medium", timeStyle: "short" });
        parts.push(el("div", { class: "disk" },
          el("div", { class: "name" }, el("div", {}, t("bkItem", { d: when, u: b.user, s: mb(b.bytes) })),
            el("div", { class: "muted", style: "font-size:12px" }, b.dir)),
          el("button", { onclick: () => { if (confirm(t("bkAsk"))) start("backup.restore", b.dir); } }, t("bkRestore"))));
      }
      const win = (r.windows || []).map((w) => el("div", { class: "disk" },
        el("div", { class: "name" }, el("div", {}, t("wmItem", { u: w.user, d: w.disk }))),
        el("button", { onclick: async () => {
          msg.replaceChildren();
          const s = await call({ cmd: "winmove.start", dir: w.dir });
          if (!s.ok) { err(s.error); return; }
          followWin();
        } }, t("wmCopy"))));
      box.replaceChildren(...parts, el("div", { class: "muted", style: "font-size:12px;margin-top:4px" }, t("bkHint")),
        ...(win.length ? [el("div", { class: "muted", style: "margin-top:8px" }, t("wm")), ...win,
          el("div", { class: "muted", style: "font-size:12px;margin-top:4px" }, t("wmHint"))] : []), msg);
    };
    await paint();
    const s = await call({ cmd: "backup.status" });
    if (s.ok && s.running) follow((s.progress || {}).step === "unpack");
    const w = await call({ cmd: "winmove.status" });
    if (w.ok && w.running) followWin();
  }

  // Developer mode (oros-system dev.go): the terminal and Linux boxes.
  async function showDev(box) {
    const msg = el("div", {});
    const err = (e) => msg.replaceChildren(el("div", { class: "msg err" },
      e === "bad name" ? t("devBadName") : e === "exists" ? t("devExists") : t("error", { e })));
    let timer = null;
    const follow = (name) => {
      if (timer) return;
      msg.replaceChildren(el("div", { class: "msg" }, t("devMaking", { n: name })));
      timer = poll(async () => {
        if (!box.isConnected) { clearInterval(timer); timer = null; return; }
        const r = await call({ cmd: "dev.status" });
        if (r.ok && r.making && !r.making.done) return;
        clearInterval(timer); timer = null;
        await paint();
        const p = (r.ok && r.making) || {};
        if (p.error) err(p.error);
        else msg.replaceChildren(el("div", { class: "msg" }, t("devMade", { n: name })));
      }, 3000);
    };
    const paint = async () => {
      const r = await call({ cmd: "dev.status" });
      if (!r.ok || !box.isConnected) return r;
      const sw = el("button", { class: "switch" + (r.on ? " on" : ""), "aria-label": t("dev"), "aria-pressed": r.on ? "true" : "false",
        onclick: async () => {
          sw.disabled = true;
          const s = await call({ cmd: "dev.set", on: !r.on });
          if (!s.ok) { sw.disabled = false; err(s.error); return; }
          msg.replaceChildren();
          paint();
        } });
      const parts = [el("div", { class: "row" }, el("span", { class: "grow muted", style: "font-size:12px" }, t("devHint")), sw)];
      if (!r.on) {
        parts.push(el("div", { class: "muted", style: "font-size:12px" }, t("devOffKeeps")));
        box.replaceChildren(...parts, msg);
        return r;
      }
      if (!r.terminal || !r.boxesOK) {
        parts.push(el("div", { class: "msg err" }, t("devMissing")));
        box.replaceChildren(...parts, msg);
        return r;
      }
      parts.push(el("div", { class: "row", style: "margin:6px 0" }, el("button", { onclick: async () => {
        const o = await call({ cmd: "dev.terminal" });
        if (!o.ok) err(o.error);
      } }, t("devTerm"))));
      parts.push(el("div", { class: "muted", style: "margin-top:6px" }, t("devBoxes")));
      const boxes = r.boxes || [];
      if (!boxes.length) parts.push(el("div", { class: "muted", style: "font-size:12px" }, t("devNoBoxes")));
      for (const b of boxes) {
        const img = String(b.image || "").split("/").pop();
        parts.push(el("div", { class: "disk" },
          el("div", { class: "name" }, el("div", {}, b.name), el("div", { class: "muted", style: "font-size:12px" }, img + " · " + (b.state || ""))),
          el("button", { onclick: async () => {
            const o = await call({ cmd: "dev.terminal", box: b.name });
            if (!o.ok) err(o.error);
          } }, t("devOpen")),
          el("button", { onclick: async () => {
            if (!confirm(t("devRemoveAsk", { n: b.name }))) return;
            const o = await call({ cmd: "dev.remove", box: b.name });
            if (!o.ok) { err(o.error); return; }
            paint();
          } }, t("devRemove"))));
      }
      const kinds = r.kinds || [];
      const label = { debian: "Debian", ubuntu: "Ubuntu", fedora: "Fedora", arch: "Arch Linux" };
      const kind = el("select", { "aria-label": t("devNew") }, ...kinds.map((k) => el("option", { value: k }, label[k] || k)));
      const name = el("input", { type: "text", value: kinds[0] || "", maxlength: "31", "aria-label": t("devName"), style: "min-width:0;flex:1", autocapitalize: "off", spellcheck: "false" });
      let typed = false;
      name.addEventListener("input", () => { typed = true; });
      kind.addEventListener("change", () => { if (!typed) name.value = kind.value; });
      const make = el("button", { class: "primary", onclick: async () => {
        const n = name.value.trim();
        if (!/^[a-z][a-z0-9-]{0,30}$/.test(n)) { err("bad name"); return; }
        make.disabled = true;
        const o = await call({ cmd: "dev.create", box: n, kind: kind.value });
        make.disabled = false;
        if (!o.ok) { err(o.error); return; }
        follow(n);
      } }, t("devMake"));
      parts.push(el("div", { class: "muted", style: "margin-top:8px" }, t("devNew")),
        el("div", { class: "row", style: "flex-wrap:wrap;gap:6px" }, kind, name, make));
      box.replaceChildren(...parts, msg);
      return r;
    };
    const r = await paint();
    if (r && r.ok && r.making && !r.making.done) follow(r.making.step || "");
  }

  async function showFirmware(box) {
    const msg = el("div", {});
    const list = el("div", {});
    const check = el("button", {}, t("fwCheck"));
    const err = (e) => msg.replaceChildren(el("div", { class: "msg err" }, t("error", { e })));
    let names = {};
    const paint = (r) => {
      if (!box.isConnected) return;
      names = {};
      for (const d of r.devices || []) names[d.id] = d;
      check.disabled = !!r.busy;
      if (r.busy) {
        const d = names[r.busy];
        msg.replaceChildren(el("div", { class: "msg" }, t("fwBusy", { d: d ? d.name : "" })));
      } else if (r.error) err(r.error);
      else if (r.done) msg.replaceChildren(el("div", { class: "msg" }, t(r.reboot ? "fwDoneReboot" : "fwDone")));
      if (!r.checked) { list.replaceChildren(); return; }
      const devs = r.devices || [];
      if (!devs.length) { list.replaceChildren(el("div", { class: "muted" }, t("fwNone"))); return; }
      list.replaceChildren(...devs.map((d) => {
        const sub = [d.version + " → " + d.release.version, d.reboot ? t("fwReboot") : "", d.release.summary].filter(Boolean).join(" · ");
        const rowEl = el("div", { class: "disk" }, el("div", { class: "name" }, el("div", {}, d.name), el("div", { class: "muted", style: "font-size:12px" }, sub)));
        if (d.wait) rowEl.append(el("div", { class: "muted", style: "font-size:12px" }, t("fwWait")));
        else rowEl.append(el("button", { disabled: !!r.busy, onclick: () => ask(d) }, t("fwUpdate")));
        return rowEl;
      }));
    };
    const follow = () => {
      const timer = poll(async () => {
        if (!box.isConnected) { clearInterval(timer); return; }
        const r = await call({ cmd: "firmware.status" });
        if (r.done && names[r.done]) r.reboot = names[r.done].reboot;
        paint(r);
        if (!r.busy) clearInterval(timer);
      }, 2000);
    };
    const ask = (d) => {
      msg.replaceChildren(el("div", { class: "msg" }, t("fwAsk", { d: d.name, v: d.release.version }),
        el("div", { class: "row", style: "margin-top:6px" },
          el("button", { class: "primary", onclick: async () => {
            msg.replaceChildren();
            const r = await call({ cmd: "firmware.update", id: d.id });
            if (!r.ok) { err(r.error === "owner only" ? t("softOwner") : r.error); return; }
            follow();
          } }, t("fwYes")),
          el("button", { onclick: () => msg.replaceChildren() }, t("fwNo")))));
    };
    check.addEventListener("click", async () => {
      check.disabled = true;
      msg.replaceChildren(el("div", { class: "muted" }, t("fwChecking")));
      const r = await call({ cmd: "firmware.check" });
      check.disabled = false;
      msg.replaceChildren();
      if (!r.ok) { err(r.error); return; }
      paint(r);
    });
    box.replaceChildren(el("div", { class: "row" }, check), list, msg, el("div", { class: "muted", style: "font-size:12px;margin-top:4px" }, t("fwHint")));
    const r = await call({ cmd: "firmware.status" });
    if (r.ok) { paint(r); if (r.busy) follow(); }
  }

  // Printers: driverless ones appear by themselves (AirPrint / IPP
  // Everywhere); Find printers lists the rest with the driver orOS would
  // use, and one can be added by its address (printers.go, K3). A test
  // page checks one works; one added here can be removed.
  async function showPrinters(box) {
    const r = await call({ cmd: "printers.list" });
    if (!box.isConnected) return;
    const msg = el("div", {});
    if (!r.ok) { box.replaceChildren(el("div", { class: "msg err" }, t("error", { e: r.error }))); return; }
    const list = r.printers || [];
    const shown = (n) => n.replace(/_/g, " ");
    const say = (ok, text) => msg.replaceChildren(el("div", { class: ok ? "msg" : "msg err" }, text));
    const rows = list.map((p) => el("div", { class: "disk" }, el("div", { class: "name" }, el("div", { title: shown(p.name) }, shown(p.name))),
      el("button", { onclick: async () => {
        const s = await call({ cmd: "printers.test", printer: p.name });
        say(s.ok, s.ok ? t("printSent", { p: shown(p.name) }) : t("error", { e: s.error }));
      } }, t("printTest")),
      p.added ? el("button", { onclick: async () => {
        if (!confirm(t("printRemoveAsk", { p: shown(p.name) }))) return;
        const s = await call({ cmd: "printers.remove", printer: p.name });
        if (!s.ok) { say(false, t("error", { e: s.error })); return; }
        showPrinters(box);
      } }, t("printRemove")) : ""));
    const add = async (req, label) => {
      say(true, t("printAdding", { p: label }));
      const s = await call(Object.assign({ cmd: "printers.add" }, req));
      if (!s.ok) { say(false, t("error", { e: s.error })); return; }
      await showPrinters(box);
      box.append(el("div", { class: "msg" }, t("printAdded", { p: shown(s.printer || label) })));
    };
    const found = el("div", {});
    const find = el("button", { onclick: async () => {
      find.disabled = true;
      found.replaceChildren(el("div", { class: "muted" }, t("printFinding")));
      const f = await call({ cmd: "printers.find" });
      find.disabled = false;
      if (!f.ok) { found.replaceChildren(el("div", { class: "msg err" }, t("error", { e: f.error }))); return; }
      const items = f.found || [];
      if (!items.length) { found.replaceChildren(el("div", { class: "muted" }, t("printFoundNone"))); return; }
      found.replaceChildren(...items.map((d) => el("div", { class: "disk" },
        el("div", { class: "name" }, el("div", { title: d.info }, d.info),
          el("div", { class: "muted", style: "font-size:12px" }, (d.kind === "usb" ? t("printUsb") : t("printNet")) + " · " + (d.driver || t("printNoDriver")))),
        d.model ? el("button", { onclick: () => add({ uri: d.uri, driver: d.model, info: d.info }, d.info) }, t("printAdd")) : "")));
    } }, t("printFind"));
    const addr = el("input", { type: "text", placeholder: t("printAddr"), style: "flex:1;min-width:0" });
    const byAddr = el("button", { onclick: () => { const a = addr.value.trim(); if (a) add({ address: a }, a); } }, t("printAddrBtn"));
    box.replaceChildren(...(list.length ? rows : [el("div", { class: "muted" }, t("printNone"))]),
      el("div", { class: "row", style: "margin-top:6px" }, find), found,
      el("div", { class: "row", style: "margin-top:6px;gap:6px" }, addr, byAddr), msg,
      el("div", { class: "muted", style: "font-size:12px;margin-top:4px" }, t("printHint")));
  }

  function paintMain() {
    const m = main;
    if (m.portable) {
      m.win.textContent = state.window === "fullscreen" ? t("winWindow") : t("winFull");
      if (has("wifi")) paintWifi(m);
      paintSound(m);
      return;
    }
    paintWifi(m);
    paintSound(m);
    m.install.hidden = !state.canInstall || !!state.notOwner;
  }

  function paintWifi(m) {
    let wifiText = t("notConnected");
    if (state.wired) wifiText = t("wired");
    if (state.wifi) wifiText = t("connectedTo", { n: state.wifi.ssid });
    if (state.wifiOn === false) wifiText = t("wifiOff");
    m.wifiText.textContent = wifiText;
    m.sw.className = "switch" + (state.wifiOn ? " on" : "");
    m.sw.setAttribute("aria-pressed", state.wifiOn ? "true" : "false");
    m.nets.hidden = state.wifiOn === false;
    if (state.wifiOn === false) m.list.replaceChildren();
  }

  // Sound, battery and brightness: the same on every edition.
  function paintSound(m) {
    const hasVolume = typeof state.volume === "number";
    m.soundRow.hidden = !hasVolume;
    m.noSound.hidden = hasVolume;
    if (hasVolume && root.activeElement !== m.range) m.range.value = String(state.volume);
    m.mute.textContent = state.muted ? t("unmute") : t("mute");
    m.battery.hidden = !state.battery;
    if (state.battery) {
      m.battery.textContent = t("battery", { p: state.battery.percent }) + (state.battery.charging ? " · " + t("charging") : "");
    }
    m.screenBox.hidden = typeof state.brightness !== "number";
    if (typeof state.brightness === "number" && root.activeElement !== m.light) m.light.value = String(state.brightness);
  }

  // System update: check the latest orOS USB release, download it onto the
  // persistence partition, then a restart starts it.
  async function showUpdate(box) {
    const st = await call({ cmd: "update.status" });
    if (!portable()) autoUpdateSwitch(box);
    if (st.ok && st.running) return followUpdate(box);
    if (st.ok && st.progress && st.progress.done && !st.progress.error) {
      box.replaceChildren(el("div", { class: "msg" }, t(portable() ? "appUpdated" : "updated")));
      return;
    }
    box.replaceChildren(el("div", { class: "row" }, el("button", { onclick: () => checkUpdate(box) }, t("updateCheck"))));
    if (st.ok && st.progress && st.progress.error) box.append(el("div", { class: "msg err" }, t("error", { e: st.progress.error })));
  }

  // The automatic system update (oros-system updateauto.go, on unless the
  // owner turns it off): a switch of its own after the update box, which
  // the box's own repaints leave in place.
  async function autoUpdateSwitch(box) {
    const r = await call({ cmd: "update.auto.get" });
    if (!r.ok || !box.isConnected || (box.nextSibling && box.nextSibling.id === "oros-update-auto")) return;
    const cb = el("input", { type: "checkbox", checked: !!r.auto, onchange: async () => {
      cb.disabled = true;
      const s = await call({ cmd: "update.auto.set", on: cb.checked });
      cb.disabled = false;
      if (!s.ok) { cb.checked = !cb.checked; toast(t("error", { e: s.error })); }
    } });
    box.after(el("label", { id: "oros-update-auto", class: "row", style: "margin-top:6px" }, cb,
      el("div", { class: "grow" }, el("div", {}, t("updateAuto")), el("div", { class: "muted" }, t("updateAutoHint")))));
  }

  async function checkUpdate(box) {
    box.replaceChildren(el("div", { class: "muted" }, t("searching")));
    const r = await call({ cmd: "update.check" });
    if (!r.ok) { box.replaceChildren(el("div", { class: "msg err" }, t("error", { e: r.error }))); return; }
    // orOS Portable updates orOS itself (kind "app"): staged for the next start.
    const app = r.kind === "app";
    if (app && r.staged) { box.replaceChildren(el("div", { class: "msg" }, t("appUpdated"))); return; }
    if (!r.available) { box.replaceChildren(el("div", { class: "muted" }, t(app ? "appUpdateNone" : "updateNone", { v: r.current || "?" }))); return; }
    box.replaceChildren(el("div", {}, app ? t("appUpdateAvail", { v: r.latest }) : t("updateAvail", { v: r.latest, mb: Math.round(r.size / 1048576) })));
    if (!r.canUpdate) { box.append(el("div", { class: "msg err" }, t("updateNoPersist"))); return; }
    box.append(el("div", { class: "row", style: "margin-top:6px" }, el("button", { class: "primary", onclick: async () => {
      const s = await call({ cmd: "update.start" });
      if (!s.ok) { box.append(el("div", { class: "msg err" }, t("error", { e: s.error }))); return; }
      followUpdate(box);
    } }, t("updateNow"))));
  }

  function followUpdate(box) {
    const msg = el("div", { class: "muted" }, t("updating", { p: 0 }));
    const bar = el("progress", { max: "100", value: "0", style: "width:100%" });
    box.replaceChildren(msg, bar);
    const timer = poll(async () => {
      if (!box.isConnected) { clearInterval(timer); return; }
      const st = await call({ cmd: "update.status" });
      const p = (st.progress) || {};
      if (portable()) {
        // The launcher knows megabytes, not the size: the bar just moves.
        bar.removeAttribute("value");
        msg.textContent = t("appUpdating", { mb: p.mb || 0 });
      } else {
        bar.value = p.percent || 0;
        msg.textContent = t("updating", { p: p.percent || 0 });
      }
      if (!st.running && p.done) {
        clearInterval(timer);
        box.replaceChildren(el("div", { class: p.error ? "msg err" : "msg" }, p.error ? t("error", { e: p.error }) : t(portable() ? "appUpdated" : "updated")));
      }
    }, 1500);
  }

  async function scan(list) {
    list.replaceChildren(el("div", { class: "muted" }, t("searching")));
    const r = await call({ cmd: "wifi.scan" });
    list.replaceChildren();
    if (!r.ok) { list.append(el("div", { class: "msg err" }, t("error", { e: r.error }))); return; }
    if (!r.networks || !r.networks.length) { list.append(el("div", { class: "muted" }, t("none"))); return; }
    r.networks.sort((a, b) => (b.inUse - a.inUse) || (b.signal - a.signal));
    for (const n of r.networks) {
      const bars = n.signal >= 70 ? "▂▄▆█" : n.signal >= 45 ? "▂▄▆" : n.signal >= 20 ? "▂▄" : "▂";
      const item = el("button", { class: "net" + (n.inUse ? " on" : "") },
        el("span", { class: "grow" }, n.ssid), n.secure ? el("span", { html: ICON.lock }) : null, el("span", { class: "muted" }, bars));
      const box = el("div", {});
      item.addEventListener("click", () => {
        if (n.inUse) return;
        if (!n.secure) { connect(n.ssid, "", box); return; }
        const { wrap, input: pw } = pwField(t("password"));
        const go = el("button", { class: "primary", onclick: () => connect(n.ssid, pw.value, box) }, t("connect"));
        pw.addEventListener("keydown", (e) => { if (e.key === "Enter") go.click(); });
        box.replaceChildren(wrap, go);
        pw.focus();
      });
      list.append(item, box);
    }
  }

  // A password field with a show/hide button.
  function pwField(placeholder) {
    const input = el("input", { type: "password", placeholder, "aria-label": placeholder, autocomplete: "off" });
    const eye = el("button", { type: "button", class: "eye", title: t("showPw"), "aria-label": t("showPw"), "aria-pressed": "false", html: ICON.eye });
    eye.addEventListener("click", () => {
      const show = input.type === "password";
      input.type = show ? "text" : "password";
      eye.innerHTML = show ? ICON.eyeOff : ICON.eye;
      eye.title = t(show ? "hidePw" : "showPw");
      eye.setAttribute("aria-label", eye.title);
      eye.setAttribute("aria-pressed", String(show));
      input.focus();
    });
    return { wrap: el("div", { class: "pw" }, input, eye), input };
  }

  async function connect(ssid, password, box) {
    box.replaceChildren(el("div", { class: "muted" }, t("connecting")));
    const r = await call({ cmd: "wifi.connect", ssid, password });
    box.replaceChildren(el("div", { class: "msg" + (r.ok ? "" : " err") }, r.ok ? t("connected") : t("error", { e: r.error })));
    refresh();
  }

  async function renderInstall() {
    view = "install";
    panel.replaceChildren(el("h2", {}, t("installTitle")), el("p", {}, t("installText")));
    const r = await call({ cmd: "install.disks" });
    if (!r.ok || !r.disks || !r.disks.length) {
      panel.append(el("div", { class: "msg err" }, r.ok ? t("noDisks") : t("error", { e: r.error })),
        el("button", { onclick: renderMain }, t("back")));
      return;
    }
    // Next to Windows (K8) comes first: it erases nothing.
    const opts = [];
    for (const d of r.disks) if (d.beside >= 24e9) opts.push({ name: d.name, beside: true, label: t("beside", { d: d.model || d.name, g: Math.round(d.beside / 1e9) }) });
    for (const d of r.disks) opts.push({ name: d.name, beside: false,
      label: (d.model || d.name) + " · " + Math.round(d.size / 1e9) + " GB" + (d.tran ? " · " + d.tran.toUpperCase() : "") });
    let chosen = opts[0];
    const sureText = el("span", {});
    const paintSure = () => { sureText.textContent = t(chosen.beside ? "besideUnderstand" : "understand"); };
    opts.forEach((o, i) => {
      const radio = el("input", { type: "radio", name: "disk", value: String(i), checked: o === chosen });
      radio.addEventListener("change", () => { chosen = o; paintSure(); });
      panel.append(el("label", { class: "chk" }, radio, el("span", {}, o.label)));
    });
    for (const d of r.disks) if (d.windows && !(d.beside >= 24e9)) panel.append(el("div", { class: "muted", style: "font-size:12px" }, t("besideRoom", { d: d.model || d.name })));
    paintSure();
    const keep = el("input", { type: "checkbox", checked: true });
    const sure = el("input", { type: "checkbox" });
    const go = el("button", { class: "danger", disabled: true }, t("installNow"));
    // Optional encryption of the installed disk's data (LUKS2): the
    // passphrase goes to oros-system through a pipe and is asked on the
    // boot screen at every start.
    const enc = el("input", { type: "checkbox" });
    const p1 = pwField(t("passphrase")), p2 = pwField(t("passphraseAgain"));
    const passMsg = el("div", { class: "msg err", hidden: true });
    const encBox = el("div", { hidden: true, style: "margin:4px 0 8px" },
      el("p", { class: "muted" }, t("encryptNote")), p1.wrap, el("div", { style: "height:6px" }), p2.wrap, passMsg);
    const passError = () => {
      if (!enc.checked) return "";
      if (!/^[\x20-\x7e]*$/.test(p1.input.value)) return t("passAscii");
      if ([...p1.input.value].length < 10) return t("passShort");
      if (p1.input.value !== p2.input.value) return t("passDiffer");
      return "";
    };
    const sync = () => {
      encBox.hidden = !enc.checked;
      const e = passError();
      const typed = p2.input.value !== "" || [...p1.input.value].length >= 10 || e === t("passAscii");
      passMsg.hidden = !e || !typed;
      passMsg.textContent = e;
      go.disabled = !sure.checked || !!e;
    };
    for (const x of [enc, sure]) x.addEventListener("change", sync);
    for (const x of [p1.input, p2.input]) x.addEventListener("input", sync);
    go.addEventListener("click", async () => {
      if (passError()) return;
      go.disabled = true;
      const req = { cmd: "install.start", disk: chosen.name, keepData: keep.checked, beside: chosen.beside };
      if (enc.checked) req.passphrase = p1.input.value;
      const s = await call(req);
      p1.input.value = p2.input.value = "";
      if (!s.ok) { panel.append(el("div", { class: "msg err" }, t("failed", { e: s.error }))); return; }
      renderProgress();
    });
    const zoneBox = el("div", { style: "margin:10px 0" });
    showTime(zoneBox, true);
    panel.append(zoneBox, el("label", { class: "chk" }, keep, el("span", {}, t("keepData"))),
      el("label", { class: "chk" }, enc, el("span", {}, t("encrypt"))), encBox,
      el("label", { class: "chk" }, sure, sureText),
      el("div", { class: "row" }, el("button", { onclick: renderMain }, t("back")), el("span", { class: "grow" }), go));
  }

  function renderProgress() {
    view = "installing";
    const fill = el("div", {});
    const msg = el("div", { class: "msg" }, t("installing"));
    panel.replaceChildren(el("h2", {}, t("installTitle")), el("div", { class: "bar" }, fill), msg);
    clearInterval(pollTimer);
    pollTimer = poll(async () => {
      const r = await call({ cmd: "install.status" });
      const p = (r && r.progress) || {};
      fill.style.width = (p.percent || 0) + "%";
      if (!p.done) return;
      clearInterval(pollTimer);
      view = "done";
      if (p.error) {
        msg.className = "msg err";
        msg.textContent = t("failed", { e: p.error });
        panel.append(el("button", { onclick: renderMain }, t("back")));
      } else {
        msg.textContent = t("installed");
        panel.append(el("div", { class: "power" },
          el("button", { class: "primary", html: ICON.power + " " + t("shutdown"), onclick: () => call({ cmd: "power.off" }) })));
      }
    }, 1000);
  }

  // Quick settings: a newer orOS has a GNOME-style panel of its own
  // (qsettings.js, #qs-btn at the right of the bar). Then our System button
  // steps back and the panel gets the computer's parts: volume and
  // brightness sliders, Wi-Fi and Bluetooth buttons and "System" (this
  // file's full panel: printers, disks, time, update, install, report), and
  // its power menu gets Restart the computer and Shut down. orOS sends the
  // DOM event "oros-qs" ("open" / "close"); the elements use its classes.
  // An older orOS without #qs-btn keeps the System button as it was.
  const qsPanel = () => document.getElementById("qs-panel");
  function qsStep() {
    if (btn && document.getElementById("qs-btn")) btn.hidden = true;
  }
  function qsCloseShell() {
    const b = document.getElementById("qs-btn");
    if (b && qsPanel()) b.click();
  }
  function qsPill(icon, title, sub, on, onMain, onMore) {
    const box = el("div", { class: "qs-pill" + (on ? " on" : "") });
    const main = el("button", { type: "button", class: "qs-pill-main", html: icon,
      onclick: (e) => { e.stopPropagation(); onMain(); } });
    if (on !== null) main.setAttribute("aria-pressed", on ? "true" : "false");
    const txt = el("span", { class: "qs-pill-text" }, el("b", {}, title));
    if (sub) txt.append(el("small", {}, sub));
    main.append(txt);
    box.append(main);
    if (onMore) box.append(el("button", { type: "button", class: "qs-pill-more", html: ICON.more,
      "aria-label": title + " · " + t("system"), title: t("system"), onclick: (e) => { e.stopPropagation(); onMore(); } }));
    return box;
  }
  function qsSlider(icon, label, value, min, onButton, onValue, live) {
    const range = el("input", { type: "range", min: String(min), max: "100", "aria-label": label });
    range.value = String(value);
    let busy = false;
    const send = async () => {
      if (busy) return;
      busy = true;
      const v = range.value;
      await onValue(Number(v));
      busy = false;
      if (range.value !== v) send();
    };
    range.addEventListener(live ? "input" : "change", send);
    const b = el("button", { type: "button", html: icon, "aria-label": label, title: label,
      onclick: (e) => { e.stopPropagation(); if (onButton) onButton(); } });
    return el("div", { class: "qs-slider" }, b, range);
  }
  // The full panel, opened from a button in orOS's panel.
  const qsOpenSystem = () => { qsCloseShell(); if (!host) open(); };

  async function qsFill() {
    const sys = document.getElementById("qs-sys");
    const pow = document.getElementById("qs-power-sys");
    if (!sys) return;
    await refresh();
    const bt = has("bt") ? await call({ cmd: "bt.list" }) : null;
    if (!sys.isConnected) return;
    const parts = [];
    if (typeof state.volume === "number" && has("sound")) {
      parts.push(qsSlider(state.muted ? ICON.speakerOff : ICON.speaker, state.muted ? t("unmute") : t("mute"), state.volume, 0,
        async () => { await call({ cmd: "volume.mute", on: !state.muted }); qsFill(); },
        (v) => call({ cmd: "volume.set", value: v }), false));
    }
    if (typeof state.brightness === "number" && has("screen")) {
      parts.push(qsSlider(ICON.sun, t("brightness"), state.brightness, 5, null,
        (v) => call({ cmd: "brightness.set", value: v }), true));
    }
    let wifiSub = t("notConnected");
    if (state.wired) wifiSub = t("wired");
    if (state.wifi) wifiSub = state.wifi.ssid;
    if (state.wifiOn === false) wifiSub = t("wifiOff");
    const grid = el("div", { class: "qs-grid" });
    if (has("wifi")) {
      grid.append(qsPill(state.wired && !state.wifi ? ICON.wired : (state.wifiOn === false ? ICON.wifiOff : ICON.wifi), t("wifi"), wifiSub, state.wifiOn !== false,
        async () => { await call({ cmd: "wifi.radio", on: state.wifiOn === false }); qsFill(); }, qsOpenSystem));
    }
    if (portable() && has("btSettings")) grid.append(qsPill(ICON.bt, t("bt"), t("btSettingsSub"), null, openBtSettings, null));
    if (bt && bt.ok) {
      const conn = (bt.devices || []).filter((d) => d.connected).map((d) => d.name);
      grid.append(qsPill(ICON.bt, t("bt"), bt.powered ? conn.join(", ") : t("btOff"), !!bt.powered,
        async () => {
          const s = await call({ cmd: "bt.power", on: !bt.powered });
          if (!s.ok) toast(btError(s.error));
          qsFill();
        }, qsOpenSystem));
    }
    grid.append(qsPill(ICON.gear, t("system"), t(portable() ? "qsMorePc" : "qsMore"), null, qsOpenSystem, null));
    // orOS puts our buttons first in its own grid (#qs-sys-pills).
    const slot = document.getElementById("qs-sys-pills");
    if (slot) slot.replaceChildren(...grid.childNodes);
    else parts.push(grid);
    sys.replaceChildren(...parts);
    if (pow) {
      const item = (label, cmd) => el("button", { type: "button", class: "qs-menu-item",
        onclick: (e) => { e.stopPropagation(); call({ cmd }); } }, label);
      if (!portable()) pow.replaceChildren(item(t("pcSleep"), "power.sleep"), item(t("qsReboot"), "power.reboot"), item(t("shutdown"), "power.off"));
      else {
        // Leaving orOS and the window first; the computer's own power
        // commands ask again.
        const menu = (label, run) => el("button", { type: "button", class: "qs-menu-item",
          onclick: (e) => { e.stopPropagation(); run(); } }, label);
        const items = [];
        if (has("window")) {
          items.push(menu(state.window === "fullscreen" ? t("winWindow") : t("winFull"),
            () => { qsCloseShell(); setWindow(state.window === "fullscreen" ? "window" : "fullscreen"); }));
        }
        if (has("exit")) items.push(menu(t("exit"), exitOros));
        const sure = (label, cmd) => confirmButton(el("button", { type: "button", class: "qs-menu-item" }), label, () => call({ cmd }));
        if (has("power") && has("sleep")) items.push(sure(t("pcSleep"), "power.sleep"));
        if (has("power")) items.push(sure(t("pcRestart"), "power.reboot"), sure(t("pcShutdown"), "power.off"));
        pow.replaceChildren(...items);
      }
    }
  }
  document.addEventListener("oros-qs", (e) => {
    qsStep();
    if (e.detail === "open") { qsFill(); powerAtSync(); }
  });

  // orOS's lock screen (orOS LOCKPOW-1): Sleep, Restart and Shut down at
  // its foot. orOS keeps an empty #lock-power-sys and sends "oros-lock"
  // ("open" / "close"). A first tap arms a button for 5 s and a second
  // one does it, so a brush of the hand turns nothing off. A portable
  // copy offers them only where the host can (caps power / sleep).
  var lockKey = "";      // var: paintButton may run before this line
  function lockFill(force) {
    const box = document.getElementById("lock-power-sys");
    if (!box) return;
    const key = state.platform + "|" + has("power") + "|" + has("sleep") + "|" + document.documentElement.lang;
    if (!force && key === lockKey && box.childNodes.length) return;   // keep an armed button armed
    lockKey = key;
    if (portable() && !has("power")) { box.replaceChildren(); return; }
    const btn = (label, cmd) => {
      const b = el("button", { type: "button", class: "lk-pow" }, label);
      let armed = 0;
      const calm = () => { armed = 0; b.textContent = label; b.classList.remove("lk-pow-armed"); };
      b.addEventListener("click", (e) => {
        e.stopPropagation();
        if (armed && Date.now() - armed < 5000) { calm(); call({ cmd }); return; }
        armed = Date.now();
        b.textContent = t("lockSure", { a: label });
        b.classList.add("lk-pow-armed");
        setTimeout(() => { if (armed && Date.now() - armed >= 5000) calm(); }, 5100);
      });
      return b;
    };
    const items = [];
    if (!portable() || has("sleep")) items.push(btn(t("sleep"), "power.sleep"));
    items.push(btn(t("restart"), "power.reboot"), btn(t("shutdown"), "power.off"));
    box.replaceChildren(...items);
  }
  document.addEventListener("oros-lock", (e) => { if (e.detail === "open") lockFill(true); });

  // Tor: the first press asks, then downloads Tor Browser into the home
  // folder (oros-system checks its signature); later presses start it at
  // once. While it downloads, the button shows how far it is.
  function torLabel(text) {
    if (torBtn) torBtn.lastChild.textContent = text;
  }
  async function openTor() {
    if (torTimer) return;
    const st = await call({ cmd: "tor.status" });
    if (st.ok && st.running) return followTor(true);
    if (st.ok && !st.installed) {
      let q = t("torAsk");
      if (st.persistent === false) q = t("torAskNoPersist") + "\n\n" + q;
      if (!confirm(q)) return;
    }
    const r = await call({ cmd: "tor.open" });
    if (!r.ok) alert(t("torError", { e: r.error }));
    else if (r.downloading) followTor(true);
    else if (r.started) torAway();
  }
  // orOS Portable in full screen would cover Tor Browser's window: orOS
  // steps aside (minimized) once that window is open and comes back in
  // full screen when it closes. orOS USB needs none of it (labwc shows the
  // newest window maximized), nor does a windowed orOS.
  let awayTimer = null;
  function torAway() {
    if (!portable() || state.window !== "fullscreen" || awayTimer) return;
    let away = false, tries = 0;
    awayTimer = poll(async () => {
      const st = await call({ cmd: "tor.status" });
      if (!away) {
        if (st.ok && st.open) { away = true; await call({ cmd: "window.away" }); return; }
        if (++tries < 30) return; // Tor Browser takes a moment to start
      } else if (st.ok && st.open) return;
      clearInterval(awayTimer);
      awayTimer = null;
      if (away) call({ cmd: "window.back" });
    }, 1500);
  }
  function followTor(tell) {
    if (torTimer) return;
    torTimer = poll(async () => {
      const st = await call({ cmd: "tor.status" });
      const p = (st.ok && st.progress) || {};
      if (st.ok && st.running) { torLabel(t("torGetting", { p: p.percent || 0 })); return; }
      clearInterval(torTimer);
      torTimer = null;
      torLabel(t("tor"));
      if (tell && p.error) alert(t("torError", { e: p.error }));
      else if (tell && p.done) torAway(); // the download starts it when done
    }, 1500);
  }


  // Open windows (WIN-1, Chris 2026-11-29; oros-system windows.go): Claude
  // desktop, the Internet window, Tor Browser and the programs each get a
  // button in orOS's top bar, before Internet. A press brings the window
  // back in front, also from minimized; its own title bar (labwc, rc.xml)
  // minimizes it again, and Alt+Tab switches too. The list comes every 3 s
  // and at once when orOS gets the focus back. Window titles come from web
  // pages, so they only ever go in as text. When Claude, beside orOS, is
  // minimized or closed, orOS takes the whole screen again. orOS USB only:
  // orOS Portable's windows are the computer's own (its taskbar).
  let winBox = null, winKey = "", winOff = false;
  const WIN_ICON = { claude: "chat", web: "globe", tor: "onion", program: "win" };
  function winName(w) {
    if (w.kind === "claude") return "Claude";
    // The Internet window by its page, so it is not one more "Internet".
    if (w.kind === "web") return String(w.title || "").replace(/ [-–—] Chromium$/, "") || t("web");
    if (w.kind === "tor") return "Tor";
    return (w.name && (w.name[lang()] || w.name.en)) || w.title || w.app;
  }
  async function winRefresh() {
    if (!winBox || winOff || !state.ok || portable() || document.hidden) return;
    const page = document.title;
    const r = await call({ cmd: "windows.list", page, trayRev });
    if (!r.ok) {
      if (r.none) { winOff = true; winBox.replaceChildren(); }
      return;
    }
    if (typeof r.trayRev === "string") trayShow(r.trayRev, r.tray);
    if (r.tiled && !r.claude) call({ cmd: "windows.fill", page });
    const list = Array.isArray(r.windows) ? r.windows : [];
    const key = lang() + JSON.stringify(list.map((w) => [w.app, w.title, w.min]));
    if (key === winKey) return;
    winKey = key;
    winBox.replaceChildren(...list.map((w) => {
      const name = String(winName(w) || "");
      const title = String(w.title || "");
      const label = el("span", { style: "overflow:hidden;text-overflow:ellipsis;white-space:nowrap" });
      label.textContent = name;
      const b = el("button", { type: "button", class: "oros-win-btn",
        style: "display:inline-flex;align-items:center;gap:4px;max-width:170px;background:none;border:0;border-bottom:2px solid " +
          (w.min ? "transparent" : "#d4af37") + ";color:inherit;font:inherit;padding:4px 6px;cursor:pointer;opacity:" + (w.min ? ".7" : "1"),
        html: ICON[WIN_ICON[w.kind] || "win"],
        onclick: async (e) => {
          e.stopPropagation();
          await call({ cmd: "windows.show", app: w.app, title: w.title, page: document.title });
          winKey = "";
          winRefresh();
        } }, label);
      b.title = (title && title !== name ? name + " · " + title : name) + (w.min ? " (" + t("winMin") + ")" : "");
      b.setAttribute("aria-label", t("winShow", { n: name }));
      return b;
    }));
  }

  // Tray icons of the programs (oros-system tray.go: Proton Mail Bridge,
  // Steam…): windows.list carries the list when it changed. A click is
  // the program's own click; a program that is only a menu, or a right
  // click, opens its menu, drawn here as text.
  let trayBox = null, trayRev = "", trayPop = null;
  const trayIconOK = (s) => typeof s === "string" && /^data:image\/(png|svg\+xml);base64,[A-Za-z0-9+/=]+$/.test(s);
  function trayShow(rev, list) {
    trayRev = rev;
    if (!trayBox) return;
    trayBox.replaceChildren(...(Array.isArray(list) ? list : []).map((it) => {
      const name = String(it.title || "");
      const b = el("button", { type: "button", class: "oros-tray-btn",
        style: "display:inline-flex;align-items:center;background:none;border:0;padding:4px 5px;cursor:pointer;color:inherit;font:inherit;" + (it.attention ? "outline:2px solid #d4af37;border-radius:6px" : ""),
        onclick: async (e) => {
          e.stopPropagation();
          const r = await call({ cmd: "tray.activate", id: String(it.id) });
          if (r.ok && r.menu) trayMenu(b, it);
        },
        oncontextmenu: (e) => { e.preventDefault(); e.stopPropagation(); trayMenu(b, it); } });
      if (trayIconOK(it.icon)) {
        const img = document.createElement("img");
        img.src = it.icon;
        img.alt = "";
        img.width = 18;
        img.height = 18;
        b.append(img);
      } else {
        b.append(el("span", { style: "max-width:90px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap" }, name || "?"));
      }
      b.title = name;
      b.setAttribute("aria-label", name);
      return b;
    }));
  }
  function trayClose() {
    if (trayPop) trayPop.remove();
    trayPop = null;
    document.removeEventListener("click", trayClose, true);
  }
  async function trayMenu(anchor, it) {
    trayClose();
    const r = await call({ cmd: "tray.menu", id: String(it.id) });
    if (!r.ok || !Array.isArray(r.items) || !r.items.length) return;
    const rect = anchor.getBoundingClientRect();
    trayPop = el("div", { role: "menu", "aria-label": t("trayMenu", { n: String(it.title || "") }),
      style: "position:fixed;z-index:2147483002;top:" + Math.round(rect.bottom + 4) + "px;left:8px;min-width:180px;max-width:min(320px,calc(100vw - 16px));max-height:70vh;overflow:auto;background:#1f1d1a;color:#e8e4dc;border:1px solid #3a352d;border-radius:10px;padding:4px;font:14px/1.4 system-ui,'Noto Sans',sans-serif;box-shadow:0 12px 40px rgba(0,0,0,.5)" });
    for (const m of r.items) {
      if (m.separator) { trayPop.append(el("div", { style: "border-top:1px solid #3a352d;margin:4px 0" })); continue; }
      const label = (m.checked === true ? "✓ " : "") + String(m.label || "");
      const row = el("button", { type: "button", role: "menuitem", disabled: m.enabled === false,
        style: "display:block;width:100%;text-align:left;background:none;border:0;color:inherit;font:inherit;padding:6px 10px;padding-left:" + (10 + 14 * (Number(m.depth) || 0)) + "px;border-radius:6px;cursor:pointer;opacity:" + (m.enabled === false ? ".5" : "1"),
        onclick: async (e) => {
          e.stopPropagation();
          trayClose();
          await call({ cmd: "tray.event", id: String(it.id), value: Number(m.id) || 0 });
        } }, label);
      trayPop.append(row);
    }
    document.documentElement.append(trayPop);
    // under the icon, inside the screen
    trayPop.style.left = Math.round(Math.max(8, Math.min(rect.left, window.innerWidth - trayPop.offsetWidth - 8))) + "px";
    setTimeout(() => document.addEventListener("click", trayClose, true), 0);
  }

  function mount() {
    const bar = document.querySelector("#oros-bar .bar-right");
    if (!bar || btn) return !!btn;
    btn = el("button", { type: "button", id: "oros-system-btn", "aria-haspopup": "dialog",
      style: "display:inline-flex;align-items:center;gap:2px;background:none;border:0;color:inherit;font:inherit;padding:4px 6px;cursor:pointer", onclick: (e) => { e.stopPropagation(); open(); } });
    // Internet: a normal browser window over orOS, for the web outside orOS.
    webBtn = el("button", { type: "button", id: "oros-web-btn",
      style: "display:inline-flex;align-items:center;gap:4px;background:none;border:0;color:inherit;font:inherit;padding:4px 6px;cursor:pointer",
      html: ICON.globe + "<span>" + t("web") + "</span>", title: t("webTitle"),
      onclick: (e) => { e.stopPropagation(); call({ cmd: "web.open" }); } });
    // Tor: the official Tor Browser over orOS, downloaded on first use.
    torBtn = el("button", { type: "button", id: "oros-tor-btn",
      style: "display:inline-flex;align-items:center;gap:4px;background:none;border:0;color:inherit;font:inherit;padding:4px 6px;cursor:pointer",
      html: ICON.onion + "<span>" + t("tor") + "</span>", title: t("torTitle"),
      onclick: (e) => { e.stopPropagation(); openTor(); } });
    winBox = el("span", { id: "oros-win-bar", role: "group", "aria-label": t("winBar"), style: "display:inline-flex;align-items:center;gap:2px;min-width:0;margin-right:4px" });
    trayBox = el("span", { id: "oros-tray-bar", role: "group", "aria-label": t("trayBar"), style: "display:inline-flex;align-items:center;gap:0;margin-right:4px" });
    bar.append(winBox, trayBox, webBtn, torBtn, btn);
    call({ cmd: "tor.status" }).then((st) => { if (st.ok && st.running) followTor(false); });
    applyPlatform();
    paintButton();
    qsStep();
    setTimeout(qsStep, 3000);   // orOS adds #qs-btn at its own boot
    refresh().then(winRefresh);
    setInterval(refresh, 30000);
    poll(winRefresh, 3000);
    window.addEventListener("focus", () => winRefresh());
    document.addEventListener("visibilitychange", () => winRefresh());
    return true;
  }

  // orOS Bridge (plugins and the sound card for Studio) runs here without a
  // window of its own, so when Studio asks to pair, its code shows over orOS.
  // The ping's answer carries the open code (oros-system reads the bridge's
  // --code-file); while one is open it is checked every 1.5 s and the box
  // goes once the code is used. orOS Portable's launcher sends none.
  let codeBox = null, codeTimer = null;
  function bridgeCode(code) {
    code = /^\d{6}$/.test(code || "") ? code : "";
    if (!code) {
      if (codeBox) codeBox.remove();
      codeBox = null;
      clearInterval(codeTimer);
      codeTimer = null;
      return;
    }
    if (!codeBox) {
      codeBox = el("div", { role: "status", "aria-live": "polite" });
      const sh = codeBox.attachShadow({ mode: "open" });
      sh.append(el("style", {}, `
        .box { position: fixed; top: 54px; left: 50%; transform: translateX(-50%); z-index: 2147483001;
          background: #1f1d1a; color: #e8e4dc; border: 1px solid #d4af37; border-radius: 12px; padding: 12px 18px;
          font: 14px/1.4 system-ui, "Noto Sans", sans-serif; box-shadow: 0 12px 40px rgba(0,0,0,.5); text-align: center; }
        .code { font-size: 34px; font-weight: 700; letter-spacing: .08em; color: #d4af37; margin-top: 4px; }`),
        el("div", { class: "box" }, el("div", { class: "t" }), el("div", { class: "code" })));
      document.documentElement.append(codeBox);
      codeTimer = poll(async () => {
        const r = await call({ cmd: "bridge.code" });
        if (r.ok) bridgeCode(r.code);
      }, 1500);
    }
    const sh = codeBox.shadowRoot;
    sh.querySelector(".t").textContent = t("bridgeCode");
    sh.querySelector(".code").textContent = code.slice(0, 3) + " " + code.slice(3);
  }

  // The sign-in window (several users on the stick): it is a page of its
  // own with no top bar, so the System button never mounts there. On
  // orOS USB, where it is the whole screen, it gets Restart and Shut down.
  if (location.pathname === "/__oros/login") {
    call({ cmd: "status" }).then((r) => {
      if (!r.ok || r.platform === "portable") return;
      const bar = document.createElement("div");
      const sh = bar.attachShadow({ mode: "closed" });
      const style = document.createElement("style");
      style.textContent = `:host { position: fixed; top: 12px; right: 12px; z-index: 10; }
        button { font: 14px system-ui, sans-serif; background: #1d1a16; color: #ede8de; border: 1px solid #3f3a32;
          border-radius: 10px; padding: 8px 12px; min-height: 40px; margin-left: 6px; cursor: pointer; }
        button:hover, button:focus-visible { border-color: #d4af37; outline: none; }`;
      sh.append(style,
        el("button", { onclick: () => call({ cmd: "power.reboot" }) }, t("restart")),
        el("button", { html: ICON.power + " " + t("shutdown"), onclick: () => call({ cmd: "power.off" }) }));
      const put = () => document.body ? document.body.append(bar) : setTimeout(put, 50);
      put();
    });
  }

  // The screen "off" where labwc cannot turn it off (oros-system desk.go):
  // orOS goes black until the next key, move or touch; swayidle's resume
  // then takes the flag away.
  let blankBox = null;
  const unblank = () => {
    if (!blankBox) return;
    blankBox.remove();
    blankBox = null;
    for (const ev of ["keydown", "pointerdown", "pointermove", "touchstart", "wheel"]) document.removeEventListener(ev, unblank, true);
  };
  function blank(on) {
    if (!on) { unblank(); return; }
    if (blankBox) return;
    blankBox = document.createElement("div");
    blankBox.setAttribute("aria-hidden", "true");
    blankBox.style.cssText = "position:fixed;inset:0;background:#000;z-index:2147483647;cursor:none";
    document.documentElement.append(blankBox);
    for (const ev of ["keydown", "pointerdown", "pointermove", "touchstart", "wheel"]) document.addEventListener(ev, unblank, true);
  }

  // Sign of life for oros-session's watchdog: the first ping waits for a
  // painted frame (a window that never paints sends none), then one every
  // 10 s while the page runs. A timer, not frames, keeps it going while the
  // Internet window covers orOS.
  // The ping also carries orOS's Keep awake (Quick settings sets
  // <html data-oros-awake="1">): oros-system holds swayidle while pings
  // say so (desk.go awakeHeld), and lets go 150 s after they stop. A
  // change is sent at once. "job" (orOS P5: <html data-oros-awake-job>,
  // a Studio render, a Photo Lab batch, a long sync) asks only that the
  // computer does not sleep; the screen may still go dark. orOS Portable
  // holds both with orOS in the background too (launcher awake.go).
  const awake = () => document.documentElement.getAttribute("data-oros-awake") === "1";
  const job = () => document.documentElement.getAttribute("data-oros-awake-job") === "1";
  // orOS's Energy saver (Quick settings; <html data-oros-saver>, "1" or
  // "0") switches the power profile too (power.go). Only real changes are
  // sent, so the person's own profile stays until the saver turns on.
  {
    let saverWas = document.documentElement.getAttribute("data-oros-saver");
    new MutationObserver(() => {
      const v = document.documentElement.getAttribute("data-oros-saver");
      if (v === saverWas || (v !== "1" && v !== "0")) return;
      const first = saverWas === null;
      saverWas = v;
      if (first && v === "0") return;
      call({ cmd: "power.saver", on: v === "1" });
    }).observe(document.documentElement, { attributes: true, attributeFilter: ["data-oros-saver"] });
    if (saverWas === "1") call({ cmd: "power.saver", on: true });
  }
  // Programs' notifications (oros-system notify.go) go to orOS's own
  // notification centre (notifications.js listens and marks the page);
  // an orOS without it gets a pop-up from here.
  const notices = (l) => {
    for (const n of Array.isArray(l) ? l : []) {
      if (document.documentElement.getAttribute("data-oros-desk-notify") === "1") {
        const act = /^[0-9a-z]{1,16}-[0-9]{1,10}$/.test(String(n.act || "")) ? String(n.act) : "";
        document.dispatchEvent(new CustomEvent("oros-desk-notify", { detail: JSON.stringify({ key: String(n.key || ""), app: String(n.app || ""), summary: String(n.summary || ""), body: String(n.body || ""), act }) }));
      } else {
        toast([n.app, n.summary].filter(Boolean).join(": "));
      }
    }
  };
  // A press on a program's notice in orOS (NOTIF-ACT): orOS fires
  // "oros-desk-act" with a JSON string { act, id } and hears
  // "oros-desk-act-done" with { id, ok, gone }. The program hears the press
  // (its default action, notify.go) and its window comes forward. The
  // attribute tells orOS a press can go somewhere on this computer.
  document.documentElement.setAttribute("data-oros-desk-act", "1");
  document.addEventListener("oros-desk-act", async (e) => {
    let q = null;
    try { q = JSON.parse(String(e.detail || "")); } catch (x) { return; }
    const act = q && typeof q.act === "string" && /^[0-9a-z]{1,16}-[0-9]{1,10}$/.test(q.act) ? q.act : "";
    const id = q && typeof q.id === "string" ? q.id.slice(0, 40) : "";
    if (!act) return;
    const r = await call({ cmd: "notify.act", id: act });
    document.dispatchEvent(new CustomEvent("oros-desk-act-done", { detail: JSON.stringify({ id, ok: !!(r && r.ok), gone: !!(r && r.error === "gone") }) }));
  });
  // A file a phone sends over Bluetooth waits for a yes (oros-system
  // obex.go); the question stays until it is answered or goes away.
  let fileBox = null, fileAsked = "";
  const btFileAsk = (a) => {
    if (!a || !a.id) {
      if (fileBox) { fileBox.remove(); fileBox = null; fileAsked = ""; }
      return;
    }
    if (a.id === fileAsked) return;
    fileAsked = a.id;
    if (!fileBox) {
      fileBox = document.createElement("div");
      const sh = fileBox.attachShadow({ mode: "open" });
      sh.append(el("style", {}, `.t { position: fixed; right: 16px; bottom: 24px; z-index: 2147483001; width: min(380px, calc(100vw - 32px));
        box-sizing: border-box; background: #1f1d1a; color: #e8e4dc; border: 1px solid #3a352d; border-radius: 12px; padding: 12px 14px;
        font: 14px/1.4 system-ui, "Noto Sans", sans-serif; box-shadow: 0 12px 40px rgba(0,0,0,.5); overflow-wrap: anywhere; }
        .r { display: flex; gap: 8px; justify-content: flex-end; margin-top: 10px; }
        button { font: inherit; background: #3a352d; color: #e8e4dc; border: none; border-radius: 8px; padding: 6px 12px; cursor: pointer; }
        button.p { background: #d4af37; color: #1b1a18; font-weight: 600; }`),
        el("div", { class: "t", role: "alertdialog" }));
    }
    const size = Number(a.size) || 0;
    const s = size >= 1e9 ? (size / 1e9).toFixed(1) + " GB" : size >= 1e6 ? (size / 1e6).toFixed(1) + " MB" : Math.max(1, Math.round(size / 1e3)) + " KB";
    const answer = (yes) => { call({ cmd: "obex.answer", id: String(a.id), on: yes }); fileBox.remove(); };
    fileBox.shadowRoot.querySelector(".t").replaceChildren(
      el("div", {}, t("btFileAsk", { d: String(a.device || "?"), f: String(a.name || "?"), s })),
      el("div", { class: "r" }, el("button", { onclick: () => answer(false) }, t("btDecline")),
        el("button", { class: "p", onclick: () => answer(true) }, t("btAccept"))));
    document.documentElement.append(fileBox);
  };
  const ping = () => call({ cmd: "ping", awake: awake(), job: job() }).then((r) => { if (r.ok) { bridgeCode(r.bridgeCode); blank(!!r.blank); notices(r.notices); btFileAsk(r.btFile); } });
  // Leaving for another site (Dropbox's sign-in): the extension's worker
  // pings meanwhile (bg.js "watchdog.away").
  window.addEventListener("pagehide", () => {
    try { chrome.runtime.sendMessage({ cmd: "watchdog.away" }, () => void chrome.runtime.lastError); } catch (e) { /* extension reloaded */ }
  });
  // Pings start once the page has painted a frame (a white window that
  // never paints gets no pings and is started again), or at once in a tab
  // loaded hidden behind another, which cannot paint (F, laptop 2026-12-22:
  // a page reloaded while hidden never pinged).
  let pinging = false;
  const startPings = (fromPaint) => {
    if (fromPaint) painted = true;
    if (pinging) return;
    pinging = true;
    ping();
    setInterval(ping, 10000);
    const want = () => (awake() ? "a" : "") + (job() ? "j" : "");
    let was = want();
    new MutationObserver(() => { if (want() !== was) { was = want(); ping(); } })
      .observe(document.documentElement, { attributes: true, attributeFilter: ["data-oros-awake", "data-oros-awake-job"] });
  };
  requestAnimationFrame(() => requestAnimationFrame(() => startPings(true)));
  if (document.visibilityState === "hidden") startPings(false);

  // The Fn keys' sign (oros-system osd.go, OSD-1): one waiting call at a
  // time; each answer with a change shows the level for 1.5 s.
  let osdBox = null, osdTimer = 0;
  const osdShow = (o) => {
    if (!osdBox) {
      osdBox = document.createElement("div");
      const sh = osdBox.attachShadow({ mode: "open" });
      sh.append(el("style", {}, `.o { position: fixed; left: 50%; bottom: 72px; transform: translateX(-50%); z-index: 2147483002;
        width: min(280px, calc(100vw - 32px)); box-sizing: border-box; background: #1f1d1a; color: #e8e4dc; border: 1px solid #3a352d;
        border-radius: 14px; padding: 12px 16px; font: 14px/1.4 system-ui, "Noto Sans", sans-serif; box-shadow: 0 12px 40px rgba(0,0,0,.5); pointer-events: none; }
        .r { display: flex; justify-content: space-between; margin-bottom: 8px; } .b { height: 6px; border-radius: 3px; background: #3a352d; overflow: hidden; }
        .f { height: 100%; background: #d4af37; } .m .f { background: #6b655b; }`),
        el("div", { class: "o", role: "status" }));
    }
    const level = Math.max(0, Math.min(100, Number(o.level) || 0));
    const name = t(o.kind === "brightness" ? "osdBright" : o.kind === "mic" ? "osdMic" : "osdVolume");
    const box = osdBox.shadowRoot.querySelector(".o");
    box.classList.toggle("m", !!o.muted);
    const fill = el("div", { class: "f" });
    fill.style.width = level + "%";
    box.replaceChildren(el("div", { class: "r" }, el("span", {}, name), el("span", {}, o.muted ? t("osdMuted") : level + "%")),
      el("div", { class: "b" }, fill));
    document.documentElement.append(osdBox);
    clearTimeout(osdTimer);
    osdTimer = setTimeout(() => osdBox.remove(), 1500);
  };
  // The power button (osd.go, PWR-ASK): Shut down, Restart or Cancel;
  // nobody answers, it shuts down after 60 s, as the button asked.
  let pwrBox = null, pwrTimer = 0;
  const pwrClose = () => { clearInterval(pwrTimer); if (pwrBox) pwrBox.remove(); pwrBox = null; };
  const pwrAsk = () => {
    if (pwrBox) return;
    let left = 60;
    pwrBox = document.createElement("div");
    const sh = pwrBox.attachShadow({ mode: "open" });
    sh.append(el("style", {}, `.w { position: fixed; inset: 0; z-index: 2147483003; background: rgba(0,0,0,.55); display: flex; align-items: center; justify-content: center; }
      .d { width: min(380px, calc(100vw - 32px)); box-sizing: border-box; background: #1f1d1a; color: #e8e4dc; border: 1px solid #3a352d; border-radius: 14px;
        padding: 18px; font: 15px/1.45 system-ui, "Noto Sans", sans-serif; box-shadow: 0 12px 40px rgba(0,0,0,.5); }
      .s { color: #a8a196; font-size: 13px; margin: 6px 0 14px; } .r { display: flex; gap: 8px; justify-content: flex-end; flex-wrap: wrap; }
      button { font: inherit; background: #3a352d; color: #e8e4dc; border: none; border-radius: 8px; padding: 8px 14px; cursor: pointer; }
      button.p { background: #d4af37; color: #1b1a18; font-weight: 600; }`));
    const sub = el("div", { class: "s" }, t("pwrAuto", { s: left }));
    const go = (cmd) => { pwrClose(); call({ cmd }); };
    const cancel = el("button", { onclick: pwrClose }, t("pwrCancel"));
    sh.append(el("div", { class: "w" }, el("div", { class: "d", role: "alertdialog" },
      el("strong", {}, t("pwrAsk")), sub,
      el("div", { class: "r" }, cancel, el("button", { onclick: () => go("power.reboot") }, t("pwrRestart")),
        el("button", { class: "p", onclick: () => go("power.off") }, t("pwrOff"))))));
    sh.addEventListener("keydown", (e) => { if (e.key === "Escape") pwrClose(); });
    document.documentElement.append(pwrBox);
    cancel.focus();
    pwrTimer = setInterval(() => {
      left -= 1;
      if (left <= 0) { go("power.off"); return; }
      sub.textContent = t("pwrAuto", { s: left });
    }, 1000);
  };
  if (window.top === window) {
    let osdSince = 0;
    // At most four calls a second whatever the host answers: each call
    // starts oros-system, and a host that answered at once kept it starting
    // 47 times a second (OSD-LOOP, 2026-12-22).
    const osdLoop = () => {
      const began = Date.now();
      call({ cmd: "osd.wait", since: osdSince }).then((r) => {
        if (!r.ok) { setTimeout(osdLoop, 30000); return; } // an older host without osd.wait
        if (r.osd && osdSince && r.n !== osdSince) (r.osd.kind === "power" ? pwrAsk() : osdShow(r.osd));
        osdSince = Number(r.n) || -1;
        setTimeout(osdLoop, Math.max(0, 250 - (Date.now() - began)));
      });
    };
    osdLoop();
    // PROG-LANG (beta.18 laptop, 2026-12-23): programs orOS starts by
    // itself (at login, in the background) take orOS's language from the
    // file this writes; before, only "Open" in the Software Center wrote
    // it, so they ran in English. Once at start and on each change.
    let langSent = "";
    const sendLang = () => {
      const l = String(localStorage.getItem("oros-lang") || navigator.language || "en").slice(0, 2);
      if (!["en", "el"].includes(l) || l === langSent) return;
      langSent = l;
      call({ cmd: "lang.set", lang: l });
    };
    setTimeout(sendLang, 5000);
    window.addEventListener("storage", (e) => { if (e.key === "oros-lang") sendLang(); });
  }

  // orOS's light or dark for the browser around it, so the Internet
  // window, its tabs and the pages in it (prefers-color-scheme) follow
  // orOS's theme. orOS USB: the desktop's colour scheme, which Chromium
  // follows at once (oros-system theme.go). orOS Portable and the desktop
  // apps: the browser profile's colour mode, taken at the browser's next
  // start (launcher theme.go). Sent when the page has settled on a theme
  // (the page starts with a default and may switch from it) and at every
  // change; a host without theme.set answers an error that is ignored.
  let themeSent = "", themeTimer = 0;
  const sendTheme = () => {
    clearTimeout(themeTimer);
    themeTimer = setTimeout(() => {
      const t = document.documentElement.getAttribute("data-theme");
      if ((t !== "light" && t !== "dark") || t === themeSent) return;
      themeSent = t;
      call({ cmd: "theme.set", theme: t });
    }, 800);
  };
  sendTheme();
  new MutationObserver(sendTheme).observe(document.documentElement, { attributes: true, attributeFilter: ["data-theme"] });

  const start = () => {
    if (mount()) return;
    const mo = new MutationObserver(() => { if (mount()) mo.disconnect(); });
    mo.observe(document.documentElement, { childList: true, subtree: true });
  };
  if (document.readyState === "loading") document.addEventListener("DOMContentLoaded", start);
  else start();
})();
