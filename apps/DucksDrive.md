---
layout: app

permalink: /DucksDrive/
description: "Lightweight Linux system tray client for Rclone FUSE mounts"
license: "MIT"

icons:
  - DucksDrive/icons/scalable/ducksdrive.svg
screenshots:
- https://raw.githubusercontent.com/Patopatetico2-lab/ducksdrive/v1.1.4/docs/assets/status-popup-active.png

authors:
  - name: "Patopatetico2-lab"
    url: "https://github.com/Patopatetico2-lab"

links:
  - type: GitHub
    url: Patopatetico2-lab/ducksdrive
  - type: Download
    url: https://github.com/Patopatetico2-lab/ducksdrive/releases

desktop:
  Desktop Entry:
    Name: DucksDrive
    Comment: Manage cloud drives with Rclone
    Exec: ducksdrive
    Icon: ducksdrive
    Terminal: false
    Type: Application
    Categories: Network
    StartupNotify: false
    StartupWMClass: ducksdrive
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
  ID: io.github.patopatetico2_lab.ducksdrive
  Name:
    C: DucksDrive
  Summary:
    C: Lightweight Linux system tray client for Rclone FUSE mounts
    pt: Cliente leve de bandeja do sistema para montagens FUSE do Rclone no Linux
    pt_BR: Cliente leve de bandeja do sistema para montagens FUSE do Rclone no Linux
  Description:
    C: >-
      <p>DucksDrive is a modern, lightweight Python (PySide6/Qt6) desktop client and GUI for mounting and managing cloud storage
      and remote drives via Rclone and FUSE3 on Linux. It brings the Windows Google Drive for Desktop and RaiDrive experience
      to Linux with a native system tray icon, a floating transfer status panel, and seamless file manager sidebar integration.</p>
  
      <ul>
        <li>Floating transfer panel with cloud storage quota, 1-click pause/resume or reconnect, per-file progress bars, transfer
      speed (MB/s), ETA, and a rolling speed chart.</li>
        <li>Supports OAuth providers (Google Drive, OneDrive, Dropbox, Box, pCloud), Proton Drive, Backblaze B2, SMB/Samba NAS,
      S3/R2/Wasabi/MinIO, WebDAV, Mega, FTP/SFTP, and end-to-end encrypted vaults (rclone crypt).</li>
        <li>Live bandwidth limiting (--bwlimit), SSD VFS cache usage meter and 1-click cache cleaner, sleep/wake auto-reconnect,
      Dark/Light/Auto theme, and Dolphin/Nautilus context menus &amp; sidebar integration.</li>
      </ul>
    pt: >-
      <p>O DucksDrive é um cliente desktop moderno e leve em Python (PySide6/Qt6) para montar e gerir armazenamento na nuvem
      e unidades remotas via Rclone e FUSE3 no Linux. Traz a experiência do Google Drive para Desktop e RaiDrive para o Linux,
      com ícone na bandeja do sistema, painel flutuante de transferências em tempo real e integração automática na barra lateral
      do gestor de ficheiros.</p>
  
      <ul>
  
      </ul>
    pt_BR: >-
      <p>O DucksDrive é um cliente desktop moderno e leve em Python (PySide6/Qt6) para montar e gerenciar armazenamento na nuvem
      e unidades remotas via Rclone e FUSE3 no Linux. Traz a experiência do Google Drive para Desktop e RaiDrive para o Linux,
      com ícone na bandeja do sistema, painel flutuante de transferências em tempo real e integração automática na barra lateral
      do gerenciador de arquivos.</p>
  
      <ul>
        <li>Painel flutuante com quota da nuvem, botão de pausar/retomar ou reconectar com 1 clique, progresso por arquivo,
      velocidade (MB/s), ETA e gráfico de velocidade em tempo real.</li>
        <li>Suporte a provedores OAuth (Google Drive, OneDrive, Dropbox, Box, pCloud), Proton Drive, Backblaze B2, SMB/Samba
      NAS, S3/R2/Wasabi/MinIO, WebDAV, Mega, FTP/SFTP e cofres criptografados ponta-a-ponta (rclone crypt).</li>
        <li>Controle de banda em tempo real (--bwlimit), medidor e limpeza de cache VFS no SSD, reconexão pós-suspensão, tema
      Claro/Escuro/Automático, atalhos na barra lateral e menu de contexto no Dolphin/Nautilus.</li>
      </ul>
  DeveloperName:
    C: Patopatetico2-lab
  ProjectLicense: MIT
  Categories:
  - Network
  - FileTools
  Keywords:
    C:
    - rclone
    - cloud
    - fuse
    - google drive
    - onedrive
    - nextcloud
    - webdav
    - s3
  Url:
    homepage: https://patopatetico2-lab.github.io/ducksdrive/
    bugtracker: https://github.com/Patopatetico2-lab/ducksdrive/issues
  Launchable:
    desktop-id:
    - io.github.patopatetico2_lab.ducksdrive.desktop
  Screenshots:
  - default: true
    caption:
      C: Floating transfer panel actively syncing files
      pt_BR: Painel flutuante sincronizando arquivos em tempo real
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/Patopatetico2-lab/ducksdrive/v1.1.4/docs/assets/status-popup-active.png
      lang: C
  - caption:
      C: Floating status panel when connected and idle
      pt_BR: Painel de status conectado e ocioso
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/Patopatetico2-lab/ducksdrive/v1.1.4/docs/assets/status-popup-idle.png
      lang: C
  - caption:
      C: Performance, VFS SSD cache, and system settings dialog
      pt_BR: Janela de configurações de desempenho, cache SSD VFS e sistema
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/Patopatetico2-lab/ducksdrive/v1.1.4/docs/assets/settings-dialog.png
      lang: C
  Releases:
  - version: 1.1.4
    unix-timestamp: 1796083200
    description:
      C: >-
        <p>Multi-cloud stability, end-to-end encryption, native desktop polish, and bucket/subpath mounting: per-remote bucket/subfolder
        mount path for S3/R2/B2/SMB/SFTP/WebDAV, optional Google Drive OAuth Client ID/Secret in new cloud wizard with non-blocking
        updates, full rclone.conf password validation and one-click encryption/decryption in GUI, native KDE Dolphin &amp; GNOME
        Nautilus context menu actions (Copy Shareable Link for files &amp; folders / Open on Web), QtDBus bundled in AppImage
        &amp; .deb for sleep/wake reconnect, aggregated multi-mount sync indicator, false-positive API throttling fix at 99-100%,
        per-remote log collection and stronger diagnostic sanitization.</p>
  - version: 1.1.2
    unix-timestamp: 1795046400
    description:
      C: >-
        <p>Dolphin responsiveness, autostart reliability, and transfer/download acceleration: 24h directory cache with 16M read-ahead
        and adaptive Google Drive pacer for instant Dolphin browsing, native multi-stream FUSE downloads (--vfs-read-chunk-streams
        4) and selectable performance profiles (Balanced, Large Downloads/Streaming, Safe Upload), built-in Parallel Turbo Transfer
        modal (rclone copy --transfers N --multi-thread-streams 4), direct Google Drive custom OAuth Client ID and Client Secret
        configuration in Cloud Settings, asymmetric Upload:Download bandwidth limits, real-time instantaneous transfer speed
        with upload/download direction indicators and API rate-limit detection, configurable SSD VFS cache retention (--vfs-cache-max-age),
        and hardened XDG/systemd autostart across KDE Plasma 6, GNOME, AppImage, and Flatpak.</p>
  - version: 1.1.1
    unix-timestamp: 1794873600
    description:
      C: >-
        <p>Bug fixes, performance optimizations, and UI redesign: redesigned transfer status popup and settings dialog with
        aligned cards and clear action hierarchy, eliminated duplicate mount notifications and tray log entries, non-blocking
        per-remote VFS refresh, preserved pause state and remote names across multi-mount switches, global keyring support via
        RCLONE_PASSWORD_COMMAND, direct mtime-cached rclone.conf reading, reduced RC telemetry polling overhead, provider-tuned
        mount chunk sizes, complete English translations, and fixed Flatpak CI release build.</p>
  - version: 1.1.0
    unix-timestamp: 1794096000
    description:
      C: >-
        <p>Security and performance hardening: dedicated per-remote Unix Domain Sockets with cryptographically random session
        authentication replacing open TCP ports, systemd/logind delay inhibitor lock preventing system shutdown and sleep while
        VFS writeback uploads are pending, Linux desktop Secret Service / Keyring integration for encrypted rclone configs via
        --password-command, real-time VFS SSD cache meter with 1-click inactive cache cleaner (vfs/forget), on-the-fly bandwidth
        limit dropdown selector, and multi-format release packaging pipeline (.deb, .pkg.tar.zst, AppImage, Flatpak).</p>
  - version: 1.0.9
    unix-timestamp: 1794096000
    description:
      C: >-
        <p>Simultaneous multi-cloud mounting (Multi-Mount) with per-remote daemons and dynamic RC ports, integrated real-time
        diagnostic log viewer with log-level filtering and clipboard export, per-remote custom mount paths and flags (including
        --drive-shared-with-me and read-only overrides), native desktop notifications via D-Bus and notify-send, GNOME Wayland
        fallback Window Mode, automated CI and Debian package generation.</p>
  - version: 1.0.8
    unix-timestamp: 1793750400
    description:
      C: >-
        <p>Recent files history in floating panel via core/transferred, VFS write-back upload queue data loss prevention, OAuth
        connectivity diagnostic and reconnect flow, quota caching and transient retry, bilateral bandwidth pausing, and VFS
        refresh directory cache action.</p>
  - version: 1.0.7
    unix-timestamp: 1793232000
    description:
      C: >-
        <p>Global Light/Dark theme propagation across all dialogs and menus, 1-click Reconnect button in the floating panel
        when offline, unified cloud management submenu, and VFS cache mode guard.</p>
  - version: 1.0.6
    unix-timestamp: 1793059200
    description:
      C: >-
        <p>Added Dark/Light/Auto theme support, SSD VFS cache usage meter and cleaner, live bandwidth limit updates via Rclone
        RC, and last_remote persistence.</p>
  ContentRating:
    oars-1.1: {}
---
