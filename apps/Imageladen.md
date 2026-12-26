---
layout: app

permalink: /Imageladen/
description: "App store for AppImages: find, install, update and roll back"
license: "GPL-3.0-only"

icons:
  - Imageladen/icons/scalable/imageladen.svg
screenshots:
- https://raw.githubusercontent.com/firsttris/imageladen/main/docs/screenshot-discover.png

authors:
  - name: "firsttris"
    url: "https://github.com/firsttris"

links:
  - type: GitHub
    url: firsttris/imageladen
  - type: Download
    url: https://github.com/firsttris/imageladen/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Imageladen
    GenericName: App store for AppImages
    GenericName[de]: App-Store für AppImages
    Comment: Find, install and update AppImages
    Comment[de]: AppImages finden, installieren und aktualisieren
    Exec: imageladen open %f
    Icon: imageladen
    Terminal: false
    Categories: System
    Keywords: AppImage
    Keywords[de]: AppImage
    MimeType: application/vnd.appimage
    StartupWMClass: Imageladen
    Actions: updates
  Desktop Action updates:
    Name: Check for updates
    Name[de]: Nach Updates suchen
    Exec: imageladen open --updates
  Desktop Action installed:
    Name: Installed apps
    Name[de]: Installierte Apps
    Exec: imageladen open --installed
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|firsttris|imageladen|latest|Imageladen-*-x86_64.AppImage.zsync
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: host
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: false
    X-AppImage-Glibc-Required: GLIBC_2.17
    X-AppImage-Payload-License: GPL-3.0

appdata:
  Type: desktop-application
  ID: io.github.firsttris.imageladen
  Name:
    C: Imageladen
  Summary:
    C: 'App store for AppImages: find, install, update and roll back'
  Description:
    C: >-
      <p>Imageladen is an app store for AppImages. Browse more than 10,000 apps, read the project&apos;s own README and
            install with one click. The files come straight from the projects&apos; GitHub releases, for your user only, without
            root.</p>
      <ul>
        <li>Discover apps by category, collection and top charts, with a full-text search that runs on your computer</li>
        <li>One-click install with a start menu entry, checked against the SHA-256 digest GitHub publishes</li>
        <li>Updates per app: install automatically, only notify, or leave alone</li>
        <li>Go back to an older version, or pin the one that works</li>
        <li>Add any GitHub project that releases an AppImage by its link</li>
        <li>Take over the AppImages you already have</li>
        <li>A command line for scripts and agents, with JSON output</li>
      </ul>
  
      <p>The interface opens in a window of its own with Chrome, Chromium, Edge or Brave, otherwise in your browser. In
            English and German. Imageladen is in beta. It does not review or sandbox the apps it installs.</p>
  ProjectLicense: GPL-3.0-only
  Categories:
  - System
  - PackageManager
  Keywords:
    C:
    - AppImage
    - app store
    - software center
    - package manager
    - install
    - update
    - rollback
    - GitHub
  Url:
    homepage: https://github.com/firsttris/imageladen
    bugtracker: https://github.com/firsttris/imageladen/issues
    help: https://firsttris.github.io/imageladen/docs/
  Launchable:
    desktop-id:
    - imageladen.desktop
  Provides:
    binaries:
    - imageladen
  Screenshots:
  - default: true
    caption:
      C: 'Discover: the app of the week, a collection and the top charts'
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/firsttris/imageladen/main/docs/screenshot-discover.png
      lang: C
  - caption:
      C: The detail page with the project's README, stars, last release and license
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/firsttris/imageladen/main/docs/screenshot-detail.png
      lang: C
  - caption:
      C: Installed apps, one of them with an update
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/firsttris/imageladen/main/docs/screenshot-installed.png
      lang: C
  - caption:
      C: Switching to another version of an app
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/firsttris/imageladen/main/docs/screenshot-versions.png
      lang: C
  ContentRating:
    oars-1.1: {}
---
