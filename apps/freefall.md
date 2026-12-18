---
layout: app

permalink: /freefall/
description: "Unofficial desktop client for OpenAI Skydive"
license: "MIT"

icons:
  - freefall/icons/scalable/freefall.svg

screenshots:
  - freefall/screenshot.png

authors:
  - name: "colonelpanic8"
    url: "https://github.com/colonelpanic8"

links:
  - type: GitHub
    url: colonelpanic8/freefall
  - type: Download
    url: https://github.com/colonelpanic8/freefall/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Freefall
    GenericName: Skydive Desktop Client
    Comment: Native Linux WebRTC client and click-through ink overlay for Skydive
    Exec: freefall --mode linux --bar
    Icon: freefall
    Terminal: false
    Categories: Utility
    Keywords: skydive
    StartupNotify: true
    StartupWMClass: freefall-bar
    Actions: demo
    X-AppImage-Version: 0.5.0
  Desktop Action demo:
    Name: Test Overlay (Demo)
    Exec: freefall --mode linux --demo
  AppImageHub:
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: host
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: false
    X-AppImage-Glibc-Required: GLIBC_2.35
    X-AppImage-Payload-License: MIT

appdata:
  Type: desktop-application
  ID: io.github.colonelpanic8.freefall
  Name:
    C: Freefall
  Summary:
    C: Unofficial desktop client for OpenAI Skydive
  Description:
    C: >-
      <p>Freefall connects a Linux desktop directly to the Skydive WebRTC
            protocol. It streams the screen as H.264 video and the microphone as
            Opus audio, draws click-through ink annotations on the desktop, and
            carries out keyboard, pointer and launcher actions.</p>
      <p>It supports GNOME and KDE Plasma through the XDG desktop portals,
            Hyprland, Sway, Niri and X11, and offers a floating control bar with
            voice input and offline wake-word activation. A signed-in Codex account
            with Skydive access is required to start a session.</p>
  ProjectLicense: MIT
  Categories:
  - Utility
  Url:
    homepage: https://github.com/colonelpanic8/freefall
    bugtracker: https://github.com/colonelpanic8/freefall/issues
  Launchable:
    desktop-id:
    - freefall.desktop
  Provides:
    binaries:
    - freefall
  Releases:
  - version: 0.5.0
    unix-timestamp: 1797292800
    description:
      C: >-
        <p>Added a parent planner that directs Skydive from a dedicated session pane, and fixed ordering of wake-word microphone
        recovery events on Linux.</p>
  - version: 0.4.2
    unix-timestamp: 1797292800
    description:
      C: >-
        <p>Fixed Linux release desktop/AppStream metadata validation on Ubuntu 22.04, Windows single-instance named-pipe reacquisition,
        and Linux CI APT setup.</p>
  - version: 0.4.1
    unix-timestamp: 1797292800
    description:
      C: >-
        <p>Fixed post-merge Linux/Windows CI issues and added automatic AUR publishing with namcap-aligned packaging.</p>
  - version: 0.4.0
    unix-timestamp: 1797292800
    description:
      C: >-
        <p>Added native OAuth sign-in, single-instance guard and system tray, audio device pickers with hot-plug recovery, interactive
        confirmation prompts, session context drawer, live overlay toggle, mic meter, in-bar diagnostics, raw RGB RTC fast-path,
        Windows WASAPI loopback, multi-monitor selection, DXGI capture and installer packaging, and Android pinch-to-zoom gestures.</p>
  - version: 0.3.1
    unix-timestamp: 1797292800
    description:
      C: >-
        <p>Enabled microphone capture by default with an always-visible mic toggle, added standalone Android client and F-Droid
        publishing, and improved international fallback fonts.</p>
  - version: 0.3.0
    unix-timestamp: 1797292800
    description:
      C: >-
        <p>Added XDG config.toml support, auto-saving desktop bar Settings menu, Niri support, X11 click-through ink overlay,
        and opt-in Linux system audio capture.</p>
  ContentRating:
    oars-1.1: {}
---
