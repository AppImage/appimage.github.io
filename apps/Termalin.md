---
layout: app

permalink: /Termalin/
description: "SSH terminal client with SFTP and cloud sync"
license: "LicenseRef-proprietary=https://termal.in/licenseLicenseRef-proprietary=https://termal.in/license"

icons:
  - Termalin/icons/512x512/in.termal.Termalin.png

screenshots:
  - Termalin/screenshot.png

authors:
  - name: "termalinapp"
    url: "https://github.com/termalinapp"

links:
  - type: GitHub
    url: termalinapp/termalin
  - type: Download
    url: https://github.com/termalinapp/termalin/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Termalin
    GenericName: SSH Terminal Client
    Comment: Cross-platform SSH terminal client with SFTP and cloud sync
    Exec: termalin %U
    Icon: in.termal.Termalin
    Terminal: false
    Categories: Network
    Keywords: SSH
    StartupWMClass: in.termal.Termalin
    StartupNotify: true
    MimeType: x-scheme-handler/ssh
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

appdata:
  Type: desktop-application
  ID: in.termal.Termalin
  Name:
    C: Termalin
  Summary:
    C: SSH terminal client with SFTP and cloud sync
  Description:
    C: >-
      <p>Termalin is a cross-platform SSH client that keeps terminals, files and
            credentials in one place.</p>
      <ul>
        <li>Terminal emulator with xterm compatibility and browser-style tabs</li>
        <li>SFTP and FTP file management, including a dual-pane file manager</li>
        <li>Host organisation with folders, tags and colours</li>
        <li>SSH key generation and management with a built-in agent</li>
        <li>Command snippets and real-time server statistics</li>
        <li>End-to-end encrypted sync of hosts and keys across devices</li>
      </ul>
  DeveloperName:
    C: Termalin
  ProjectLicense: LicenseRef-proprietary=https://termal.in/license
  Categories:
  - Network
  - RemoteAccess
  - System
  Url:
    homepage: https://termal.in
  Launchable:
    desktop-id:
    - in.termal.Termalin.desktop
  Releases:
  - version: 0.1.43
    unix-timestamp: 1790985600
  ContentRating:
    oars-1.1: {}
---
