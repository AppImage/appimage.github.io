---
layout: app

permalink: /jsBudbrainWorld/
description: "Build a cosy island village and watch it come to life"
license: "LicenseRef-proprietaryLicenseRef-proprietary"

icons:
  - jsBudbrainWorld/icons/128x128/jsBudbrainWorld.png
screenshots:
- https://www.budbrain.de/budbrain-software/images/linux/budbrainsworld-1-dorf-nacht.png

authors:

links:
  - type: Download
    url: https://www.budbrain.de/appimage/jsbudbrainworld-x86_64.AppImage

desktop:
  Desktop Entry:
    Type: Application
    Name: Budbrain's World
    GenericName: Village Builder
    GenericName[de]: Dorfaufbau
    Comment: Build a cosy island village and watch it come to life
    Comment[de]: Bau ein gemütliches Inseldorf und sieh zu, wie es lebendig wird
    Exec: jsBudbrainWorld
    Icon: jsBudbrainWorld
    Terminal: false
    Categories: Game
    Keywords: village
    Keywords[de]: Dorf
    StartupNotify: true
    StartupWMClass: jsBudbrainWorld
    X-AppImage-Version: 1.2.0
  AppImageHub:
    X-AppImage-UpdateInformation: zsync|https://www.budbrain.de/appimage/jsbudbrainworld-x86_64.AppImage.zsync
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
  ID: de.budbrain.jsBudbrainWorld
  Name:
    C: Budbrain's World
  Summary:
    C: Build a cosy island village and watch it come to life
    de: Bau ein gemütliches Inseldorf und sieh zu, wie es lebendig wird
  Description:
    C: >-
      <p>Turn a quiet stretch of coast into a lively village. Plant fields, keep animals and open workshops – and your villagers
      get to work on their own.</p>
  
      <ul>
        <li>Fields, orchards, animals and workshops that keep running while you are away</li>
        <li>Villagers with jobs, skills, families and wishes of their own</li>
        <li>A market with prices that rise and fall</li>
        <li>Ships, sea voyages and new islands to settle</li>
        <li>Seasons, day and night, weather and festive lights</li>
      </ul>
    de: >-
      <p>Mach aus einem stillen Küstenstreifen ein lebendiges Dorf. Bestell Felder, halte Tiere, eröffne Werkstätten – und deine
      Bewohner machen sich von selbst an die Arbeit.</p>
  
      <ul>
        <li>Felder, Obstgärten, Tiere und Werkstätten, die weiterlaufen, während du weg bist</li>
        <li>Bewohner mit Berufen, Fähigkeiten, Familien und eigenen Wünschen</li>
        <li>Ein Markt mit Preisen, die steigen und fallen</li>
        <li>Schiffe, Seereisen und neue Inseln zum Besiedeln</li>
        <li>Jahreszeiten, Tag und Nacht, Wetter und festliche Lichter</li>
      </ul>
  ProjectLicense: LicenseRef-proprietary
  Url:
    homepage: https://www.budbrain.de
  Launchable:
    desktop-id:
    - de.budbrain.jsBudbrainWorld.desktop
  Screenshots:
  - default: true
    caption:
      C: Your village at night – warm windows, lanterns and lights
      de: Dein Dorf bei Nacht – warme Fenster, Laternen und Lichter
    thumbnails: []
    source-image:
      url: https://www.budbrain.de/budbrain-software/images/linux/budbrainsworld-1-dorf-nacht.png
      lang: C
  - caption:
      C: Fields, workshops and villagers at work
      de: Felder, Werkstätten und Bewohner bei der Arbeit
    thumbnails: []
    source-image:
      url: https://www.budbrain.de/budbrain-software/images/linux/budbrainsworld-2-dorf-tag.png
      lang: C
  - caption:
      C: Prices on the market rise and fall
      de: Auf dem Markt steigen und fallen die Preise
    thumbnails: []
    source-image:
      url: https://www.budbrain.de/budbrain-software/images/linux/budbrainsworld-3-markt.png
      lang: C
  - caption:
      C: Build houses, workshops and decorations as you like
      de: Häuser, Werkstätten und Deko nach Lust und Laune bauen
    thumbnails: []
    source-image:
      url: https://www.budbrain.de/budbrain-software/images/linux/budbrainsworld-4-bauen.png
      lang: C
  - caption:
      C: When a fire breaks out, the fire brigade turns out
      de: Brennt es, rückt die Feuerwehr aus
    thumbnails: []
    source-image:
      url: https://www.budbrain.de/budbrain-software/images/linux/budbrainsworld-5-feuerwehr.png
      lang: C
  - caption:
      C: Every villager with a job, skills and wishes
      de: Jeder Bewohner mit Beruf, Fähigkeiten und Wünschen
    thumbnails: []
    source-image:
      url: https://www.budbrain.de/budbrain-software/images/linux/budbrainsworld-6-bewohner.png
      lang: C
  Releases:
  - version: 1.2.0
    unix-timestamp: 1797120000
    description:
      C: >-
        <ul>
          <li>New title music</li>
          <li>Small improvements and bug fixes</li>
        </ul>
  - version: 0.1.1
    unix-timestamp: 1797120000
    description:
      C: >-
        <ul>
          <li>New: fire protection for every house – extinguisher, smoke alarm, sprinklers</li>
          <li>No more fires while you are away</li>
          <li>Small improvements and bug fixes</li>
        </ul>
  - version: 0.1.0
    unix-timestamp: 1797120000
    description:
      C: >-
        <p>First release.</p>
  ContentRating:
    oars-1.1: {}
---
