---
layout: app

permalink: /WireFerry/
description: "Send files and messages between your devices"
license: "GPL-3.0-only"

icons:
  - WireFerry/icons/scalable/wireferry.svg

screenshots:
  - WireFerry/screenshot.png

authors:
  - name: "d-ranjan"
    url: "https://github.com/d-ranjan"

links:
  - type: GitHub
    url: d-ranjan/wireferry
  - type: Download
    url: https://github.com/d-ranjan/wireferry/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: WireFerry
    GenericName: File sharing
    Comment: Send files, folders and messages to the devices around you
    Exec: wireferry
    Icon: wireferry
    Terminal: false
    Categories: Network
    Keywords: share
    StartupWMClass: wireferry
    SingleMainWindow: true
    X-AppImage-Name: WireFerry
    X-AppImage-Version: 0.2.4
    X-AppImage-Arch: x86_64
    X-AppImage-Homepage: https://github.com/d-ranjan/wireferry
    X-AppImage-UpdateURL: https://github.com/d-ranjan/wireferry
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|d-ranjan|wireferry|latest|WireFerry-*-x86_64.AppImage.zsync
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: host
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: false
    X-AppImage-Glibc-Required: GLIBC_2.28
    X-AppImage-Payload-License: GPL-3.0

appdata:
  Type: desktop-application
  ID: in.drhost.wireferry
  Name:
    C: WireFerry
  Summary:
    C: Send files and messages between your devices
  Description:
    C: >-
      <p>WireFerry sends files, folders, links and messages between the PCs and phones on your own Wi-Fi or local network. Every
      connection is encrypted, and there is no account, server or internet needed.</p>
  
      <ul>
        <li>A conversation for each device, kept until you delete it</li>
        <li>A transfer that was cut off continues where it stopped</li>
        <li>A folder can be kept the same on two computers</li>
        <li>Also for Windows, Mac and Android</li>
      </ul>
  ProjectLicense: GPL-3.0-only
  Url:
    homepage: https://wireferry.drhost.in/
    bugtracker: https://github.com/d-ranjan/wireferry/issues
  Launchable:
    desktop-id:
    - wireferry.desktop
  Provides:
    binaries:
    - wireferry
  Releases:
  - version: 0.2.4
    unix-timestamp: 1798329600
  ContentRating:
    oars-1.1:
      social-chat: intense
---
