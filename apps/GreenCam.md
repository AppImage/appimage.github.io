---
layout: app

permalink: /GreenCam/
description: "Virtual green backdrop, backgrounds, and live effects for OBS and calls"
license: "Apache-2.0"

icons:
  - GreenCam/icons/128x128/greencam.png

screenshots:
  - GreenCam/screenshot.png

authors:
  - name: "nhtua"
    url: "https://github.com/nhtua"

links:
  - type: GitHub
    url: nhtua/greencam
  - type: Download
    url: https://github.com/nhtua/greencam/releases

desktop:
  Desktop Entry:
    Version: 1.0
    Type: Application
    Name: GreenCam
    Comment: Virtual green backdrop, backgrounds, and live effects for OBS and calls
    Exec: greencam
    Icon: greencam
    Terminal: false
    Categories: AudioVideo
    StartupNotify: true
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
    X-AppImage-Payload-License: Apache-2.0

appdata:
  Type: desktop-application
  ID: com.greencam.GreenCam
  Name:
    C: GreenCam
  Summary:
    C: Virtual green backdrop, backgrounds, and live effects for OBS and calls
  Description:
    C: >-
      <p>Turn any webcam into a local-AI virtual camera with no physical green screen required.
            GreenCam combines AI background removal, chroma-keying, drag-and-drop layer stacks,
            stickers, color grades, and saved Looks in real time for OBS, Zoom, Discord, and browsers.</p>
  DeveloperName:
    C: GreenCam Open-Source Project
  ProjectLicense: Apache-2.0
  Categories:
  - AudioVideo
  - Video
  - Recorder
  Url:
    homepage: https://github.com/nhtua/greencam
    bugtracker: https://github.com/nhtua/greencam/issues
  Icon:
    remote:
    - url: https://raw.githubusercontent.com/nhtua/greencam/main/crates/greencam-ui/assets/icon-512x512.png
      width: 512
      height: 512
  Launchable:
    desktop-id:
    - com.greencam.GreenCam.desktop
  Provides:
    binaries:
    - greencam
  Releases:
  - version: 2.5.3
    unix-timestamp: 1798588800
    description:
      C: >-
        <p>Fix camera switching freeze and DeviceBusy errors, add tray camera on/off toggle with busy notice, add close-to-tray
        floating notice, and refine the rounded black viewport container.</p>
  - version: 2.5.2
    unix-timestamp: 1798588800
    description:
      C: >-
        <p>Bundle libxkbcommon-x11 runtime libraries in the Linux AppImage for minimal hosts.</p>
  - version: 2.5.1
    unix-timestamp: 1798588800
    description:
      C: >-
        <p>Improve Linux AppImage compatibility (Ubuntu 22.04 glibc baseline), AppImage naming, and AppStream metadata.</p>
  ContentRating:
    oars-1.1: {}
---
