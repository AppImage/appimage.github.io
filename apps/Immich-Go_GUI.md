---
layout: app

permalink: /Immich-Go_GUI/
description: "Desktop GUI for immich-go bulk media operations"
license: "MIT"

icons:
  - Immich-Go_GUI/icons/505x512/immich-go-gui.png

screenshots:
  - Immich-Go_GUI/screenshot.png

authors:
  - name: "shitan198u"
    url: "https://github.com/shitan198u"

links:
  - type: GitHub
    url: shitan198u/immich-go-gui
  - type: Download
    url: https://github.com/shitan198u/immich-go-gui/releases

desktop:
  Desktop Entry:
    Name: Immich-Go GUI
    GenericName: Photo Backup Utility
    Comment: Desktop GUI for immich-go bulk media operations
    Exec: Immich-Go-GUI
    Icon: immich-go-gui
    Type: Application
    Terminal: false
    Categories: Utility
    Keywords: photo
    StartupNotify: true
    StartupWMClass: Immich-Go-GUI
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
    X-AppImage-Glibc-Required: GLIBC_2.34
    X-AppImage-Payload-License: MIT

appdata:
  Type: desktop-application
  ID: io.github.shitan198u.immich-go-gui
  Name:
    C: Immich-Go GUI
  Summary:
    C: Desktop GUI for immich-go bulk media operations
  Description:
    C: >-
      <p>Immich-Go GUI is an unofficial, user-friendly graphical interface for the immich-go CLI tool. It simplifies uploading,
      archiving, and organizing photos and videos on your Immich server.</p>
  
      <p>Whether you are migrating from Google Photos with Takeout archives, uploading local folders, Apple Photos, or archiving
      your Immich server, this tool provides a native, robust interface to manage tasks without touching the terminal.</p>
  
      <ul>
        <li>Upload from local folders, Google Photos Takeout archives, Apple Photos, and more.</li>
        <li>Archive photos and metadata from your Immich server.</li>
        <li>Organize assets and manage RAW+JPEG/HEIC+JPEG stacking automatically.</li>
        <li>Extensive filtering options for dates, albums, tags, and camera models.</li>
      </ul>
  DeveloperName:
    C: shitan198u
  ProjectLicense: MIT
  Categories:
  - Utility
  Keywords:
    C:
    - photo
    - backup
    - immich
    - uploader
    - sync
  Url:
    homepage: https://github.com/shitan198u/immich-go-gui
    bugtracker: https://github.com/shitan198u/immich-go-gui/issues
  Icon:
    stock: immich-go-gui
  Launchable:
    desktop-id:
    - immich-go-gui.desktop
  Provides:
    binaries:
    - Immich-Go-GUI
  ContentRating:
    oars-1.1: {}
---
