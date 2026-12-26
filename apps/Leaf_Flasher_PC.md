---
layout: app

permalink: /Leaf_Flasher_PC/
description: "Flash Android ROMs, payload.bin OTAs, partitions, and ADB Sideload ZIPs"
license: "Apache-2.0"

icons:
  - Leaf_Flasher_PC/icons/512x512/leafflasher.png

screenshots:
  - Leaf_Flasher_PC/screenshot.png

authors:
  - name: "devvsid"
    url: "https://github.com/devvsid"

links:
  - type: GitHub
    url: devvsid/LeafFlasher-PC
  - type: Download
    url: https://github.com/devvsid/LeafFlasher-PC/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Leaf Flasher
    Comment: Flash Android ROMs, payload.bin OTAs, partitions, and ADB sideloads
    Exec: leafflasher
    Icon: leafflasher
    Terminal: false
    Categories: Utility
    StartupWMClass: LeafFlasher
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|devvsid|LeafFlasher-PC|latest|LeafFlasher-PC-*-x86_64.AppImage.zsync
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: host
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: false
    X-AppImage-Glibc-Required: GLIBC_2.14

appdata:
  Type: desktop-application
  ID: io.github.devvsid.LeafFlasher
  Name:
    C: Leaf Flasher PC
  Summary:
    C: Flash Android ROMs, payload.bin OTAs, partitions, and ADB Sideload ZIPs
  Description:
    C: >-
      <p>Open-source Windows and Linux desktop ROM, payload.bin, partition .img, and ADB Sideload flasher with bundled Google
      Platform Tools and 35-language UI support.</p>
  ProjectLicense: Apache-2.0
  Url:
    homepage: https://github.com/devvsid/LeafFlasher-PC
  Launchable:
    desktop-id:
    - leafflasher.desktop
---
