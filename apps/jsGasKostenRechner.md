---
layout: app

permalink: /jsGasKostenRechner/
description: "See what your gas costs, straight from your meter reading"
license: "LicenseRef-proprietaryLicenseRef-proprietary"

icons:
  - jsGasKostenRechner/icons/128x128/jsgaskostenrechner.png
screenshots:
- https://www.budbrain.de/budbrain-software/images/linux/jsgaskostenrechner_01-costs-dark.png

authors:

links:
  - type: Download
    url: https://www.budbrain.de/appimage/jsgaskostenrechner-x86_64.AppImage

desktop:
  Desktop Entry:
    Type: Application
    Name: jsGasKostenRechner
    GenericName: Gas Cost Calculator
    GenericName[de]: Gaskosten-Rechner
    Comment: See what your gas costs, straight from your meter reading
    Comment[de]: Gaskosten aus dem Zählerstand berechnen
    Exec: jsGasKostenRechner
    Icon: jsgaskostenrechner
    Terminal: false
    Categories: Office
    Keywords: gas
    StartupWMClass: jsGasKostenRechner
    X-AppImage-Version: 1.0.0
  AppImageHub:
    X-AppImage-UpdateInformation: zsync|https://www.budbrain.de/appimage/jsgaskostenrechner-x86_64.AppImage.zsync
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

appdata:
  Type: desktop-application
  ID: de.budbrain.jsGasKostenRechner
  Name:
    C: jsGasKostenRechner
  Summary:
    C: See what your gas costs, straight from your meter reading
  Description:
    C: >-
      <p>Enter your previous and current meter reading – the app converts the cubic metres into kWh just like your gas bill
      and shows what the period costs.</p>
  
      <ul>
        <li>Costs from your meter reading, worked out like your gas bill</li>
        <li>Works with the prices of any gas supplier</li>
        <li>Save periods and see the total for each year</li>
        <li>Shows whether your monthly payment covers the costs</li>
        <li>Saved periods keep their prices, even after a price rise</li>
        <li>Undo and redo every change</li>
        <li>Available in 20 languages</li>
      </ul>
  ProjectLicense: LicenseRef-proprietary
  Categories:
  - Office
  - Finance
  Url:
    homepage: https://www.budbrain.de
  Launchable:
    desktop-id:
    - jsgaskostenrechner.desktop
  Provides:
    binaries:
    - jsGasKostenRechner
  Screenshots:
  - default: true
    caption:
      C: Costs from the current meter reading with your tariff
    thumbnails: []
    source-image:
      url: https://www.budbrain.de/budbrain-software/images/linux/jsgaskostenrechner_01-costs-dark.png
      lang: C
  - caption:
      C: Pick the reading date from the calendar
    thumbnails: []
    source-image:
      url: https://www.budbrain.de/budbrain-software/images/linux/jsgaskostenrechner_02-calendar-light.png
      lang: C
  - caption:
      C: Undo and redo every change
    thumbnails: []
    source-image:
      url: https://www.budbrain.de/budbrain-software/images/linux/jsgaskostenrechner_03-undo-dark.png
      lang: C
  - caption:
      C: Saved periods with the total for each year
    thumbnails: []
    source-image:
      url: https://www.budbrain.de/budbrain-software/images/linux/jsgaskostenrechner_04-all-years-light.png
      lang: C
  - caption:
      C: Choose from 20 languages
    thumbnails: []
    source-image:
      url: https://www.budbrain.de/budbrain-software/images/linux/jsgaskostenrechner_05-languages-dark.png
      lang: C
  Releases:
  - version: 1.0.0
    unix-timestamp: 1796428800
    description:
      C: >-
        <p>First release</p>
  ContentRating:
    oars-1.1: {}
---
