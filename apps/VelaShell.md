---
layout: app

permalink: /VelaShell/
description: "SSH, SFTP and FTP terminal client"
license: "AGPL-3.0-or-later"

icons:
  - VelaShell/icons/1024x1024/velashell.png

screenshots:
  - VelaShell/screenshot.png

authors:
  - name: "joesdu"
    url: "https://github.com/joesdu"

links:
  - type: GitHub
    url: joesdu/VelaShell
  - type: Download
    url: https://github.com/joesdu/VelaShell/releases

desktop:
  Desktop Entry:
    Name: VelaShell
    Comment: Cross-platform SSH terminal client
    Exec: VelaShell
    Icon: velashell
    Type: Application
    Categories: System
    Keywords: ssh
    Terminal: false
    StartupWMClass: VelaShell.App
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
    X-AppImage-Payload-License: AGPL-3.0

appdata:
  Type: desktop-application
  ID: io.github.joesdu.VelaShell
  Name:
    C: VelaShell
  Summary:
    C: SSH, SFTP and FTP terminal client
  Description:
    C: >-
      <p>VelaShell is a cross-platform terminal client for sysadmins and developers, built on .NET and Avalonia.
            It runs on Linux, Windows and macOS.</p>
      <ul>
        <li>SSH terminal with a VT terminal engine, local terminals and SFTP/FTP file browsing</li>
        <li>Draggable split workspace with tabs</li>
        <li>Local, remote and dynamic port forwarding</li>
        <li>Import connections from ~/.ssh/config, WinSCP and Xshell</li>
        <li>Plugin system with a plugin marketplace</li>
      </ul>
  ProjectLicense: AGPL-3.0-or-later
  Url:
    homepage: https://github.com/joesdu/VelaShell
    bugtracker: https://github.com/joesdu/VelaShell/issues
  Launchable:
    desktop-id:
    - VelaShell.desktop
  Provides:
    binaries:
    - VelaShell
  Releases:
  - version: 1.9.6
    unix-timestamp: 1796256000
  ContentRating:
    oars-1.1: {}
---
