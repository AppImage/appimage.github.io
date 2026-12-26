---
layout: app

permalink: /open-hf-2800/
description: "Open-source 2.8 kHz high-throughput HF digital radio modem"
license: "MIT"

icons:
  - open-hf-2800/icons/256x256/open-hf-2800.png

screenshots:
  - open-hf-2800/screenshot.png

authors:
  - name: "NT7S"
    url: "https://github.com/NT7S"

links:
  - type: GitHub
    url: NT7S/open-hf-2800
  - type: Download
    url: https://github.com/NT7S/open-hf-2800/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Open-HF-2800
    GenericName: HF Digital Transceiver Client
    Comment: Open-source 2.8 kHz high-throughput HF data modem client
    Exec: ohf-gui
    Icon: open-hf-2800
    Terminal: false
    Categories: Network
    Keywords: ham
    StartupWMClass: open-hf-2800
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
  ID: io.github.nt7s.open_hf_2800
  Name:
    C: Open-HF-2800
  Summary:
    C: Open-source 2.8 kHz high-throughput HF digital radio modem
  Description:
    C: >-
      <p>Open-HF-2800 is an open-source, FCC Part 97-compliant high-throughput HF
            digital data modem and desktop transceiver client. It pairs a native Rust
            UW-SC-FDE + APSK + QC-LDPC + IR-HARQ modem daemon (ohf-modemd) with a
            desktop GUI (ohf-gui) featuring a live waterfall, constellation and channel
            health coaching, 4-slot Rapid QSO, Winlink/Pat VARA-compatible TNC bridge,
            and KISS-over-TCP.</p>
  ProjectLicense: MIT
  Categories:
  - Network
  - HamRadio
  - Utility
  Url:
    homepage: https://github.com/NT7S/open-hf-2800
    bugtracker: https://github.com/NT7S/open-hf-2800/issues
  Launchable:
    desktop-id:
    - open-hf-2800.desktop
  ContentRating:
    oars-1.1: {}
---
