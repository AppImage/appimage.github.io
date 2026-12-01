---
layout: app

permalink: /SystemTrayMenu/
description: "Your folders as a fast menu in the system tray"
license: "LicenseRef-proprietary=https://hofknecht.eu/terms.html"

icons:
  - SystemTrayMenu/icons/scalable/systemtraymenu.svg
screenshots:
- https://hofknecht.eu/systemtraymenu/img/link-vorschau-en.jpg

authors:

links:
  - type: Download
    url: https://hofknecht.eu/systemtraymenu/latest/SystemTrayMenu-linux-x64.AppImage?ref=appimagehub

desktop:
  Desktop Entry:
    Type: Application
    Name: SystemTrayMenu
    GenericName: Folder menu
    GenericName[de]: Ordnermenü
    Comment: Your folders as a fast menu in the system tray
    Comment[de]: Deine Ordner als schnelles Menü im Infobereich
    Exec: systemtraymenu
    Icon: systemtraymenu
    Terminal: false
    StartupNotify: false
    Categories: Utility
    Keywords: folder
    Keywords[de]: Ordner
    X-AppImage-Version: 3.2.0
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
    X-AppImage-Glibc-Required: GLIBC_2.39

appdata:
  Type: desktop-application
  ID: de.systemtraymenu.app
  Name:
    C: SystemTrayMenu
  Summary:
    C: Your folders as a fast menu in the system tray
    de: Deine Ordner als schnelles Menü im Infobereich
  Description:
    C: >-
      <p>SystemTrayMenu shows a folder and its subfolders as a menu from the system tray. Open files, programs and
            links with a click or a key press, search by typing, drag and drop entries. The same menu runs on Windows,
            macOS and Linux; a folder in the cloud gives every computer the same entries.</p>
      <p>Free to try for 14 days, then a one-time license.</p>
  
      <p>The tray icon needs a StatusNotifier tray: KDE Plasma, or GNOME with the AppIndicator extension.</p>
    de: >-
      <p>SystemTrayMenu zeigt einen Ordner samt Unterordnern als Menü aus dem Infobereich. Dateien, Programme und
            Links öffnen sich per Klick oder Tastendruck, Tippen sucht, Einträge lassen sich ziehen und ablegen. Dasselbe
            Menü läuft unter Windows, macOS und Linux; ein Ordner in der Cloud gibt allen Rechnern dieselben Einträge.</p>
      <p>14 Tage kostenlos testen, dann eine einmalige Lizenz.</p>
  
      <p>Das Symbol braucht einen Infobereich für StatusNotifier: KDE Plasma oder GNOME mit der Erweiterung AppIndicator.</p>
  ProjectLicense: LicenseRef-proprietary=https://hofknecht.eu/terms.html
  Categories:
  - Utility
  Url:
    homepage: https://hofknecht.eu/systemtraymenu/
    help: https://hofknecht.eu/systemtraymenu/hilfe/
  Launchable:
    desktop-id:
    - de.systemtraymenu.app.desktop
  Screenshots:
  - default: true
    caption:
      C: The menu with three levels open
    thumbnails: []
    source-image:
      url: https://hofknecht.eu/systemtraymenu/img/link-vorschau-en.jpg
      lang: C
  Releases:
  - version: 3.2.0
    unix-timestamp: 1796083200
  ContentRating:
    oars-1.1: {}
---
