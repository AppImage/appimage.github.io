---
layout: app

permalink: /FifoCalculator/
description: "Calculate capital gains and losses using the FIFO method"

icons:
  - FifoCalculator/icons/256x256/fifocalculator.png

screenshots:
  - FifoCalculator/screenshot.png

authors:
  - name: "SuperJMN"
    url: "https://github.com/SuperJMN"

links:
  - type: GitHub
    url: SuperJMN/Avalonia-FifoCalculator
  - type: Download
    url: https://github.com/SuperJMN/Avalonia-FifoCalculator/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: FIFOCalculator
    Exec: "/usr/bin/FIFOCalculator.Desktop"
    Terminal: false
    StartupWMClass: FIFOCalculator.Desktop
    Icon: fifocalculator
    Comment: Calculate capital gains and losses using the FIFO method
    Categories: Utility
    X-AppImage-Version: 1.0.64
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
    X-AppImage-Glibc-Required: GLIBC_2.27

appdata:
  Type: desktop-application
  ID: io.github.superjmn.fifocalculator
  Name:
    C: FIFOCalculator
  Summary:
    C: Calculate capital gains and losses using the FIFO method
  Description:
    C: >-
      <p>Calculate capital gains and losses using the FIFO method</p>
  Url:
    homepage: https://github.com/SuperJMN/Avalonia-FifoCalculator
  Launchable:
    desktop-id:
    - io.github.superjmn.fifocalculator.desktop
---
