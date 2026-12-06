---
layout: app

permalink: /jsFestiveDesk/
description: "A twinkling Christmas tree and festive lights for your desktop"
license: "LicenseRef-proprietaryLicenseRef-proprietary"

icons:
  - jsFestiveDesk/icons/128x128/jsfestivedesk.png
screenshots:
- https://www.budbrain.de/budbrain-software/images/linux/jsfestivedesk_01-tree.png

authors:

links:
  - type: Download
    url: https://www.budbrain.de/appimage/jsfestivedesk-x86_64.AppImage

desktop:
  Desktop Entry:
    Type: Application
    Name: jsFestiveDesk
    GenericName: Desktop Decoration
    GenericName[de]: Desktop-Dekoration
    Comment: A twinkling Christmas tree and festive lights for your desktop
    Comment[de]: Ein funkelnder Weihnachtsbaum und festliche Lichter für den Desktop
    Exec: jsFestiveDesk
    Icon: jsfestivedesk
    Terminal: false
    Categories: Utility
    Keywords: christmas
    StartupWMClass: jsfestivedesk
    X-AppImage-Version: 1.0.0
  AppImageHub:
    X-AppImage-UpdateInformation: zsync|https://www.budbrain.de/appimage/jsfestivedesk-x86_64.AppImage.zsync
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
  ID: de.budbrain.jsFestiveDesk
  Name:
    C: jsFestiveDesk
  Summary:
    C: A twinkling Christmas tree and festive lights for your desktop
    de: Ein funkelnder Weihnachtsbaum und festliche Lichter für den Desktop
  Description:
    C: >-
      <p>A beautiful Christmas tree stands on your desktop, its lights twinkling, presents underneath and snow settling on the
      branches. Click the star and it plays Silent Night on chimes while the tree lights up along with the music.</p>
  
      <p>Decorate it your way, save your looks as profiles – or choose a Hanukkah menorah, Diwali lamps, Ramadan lanterns or
      Lunar New Year lanterns instead.</p>
  
      <ul>
        <li>Baubles, angels, candy canes, bells, tinsel and presents to place</li>
        <li>Any size, stays where you put it</li>
        <li>Available in 83 languages</li>
      </ul>
    de: >-
      <p>Ein wunderschöner Weihnachtsbaum steht auf Ihrem Desktop: Die Lichter funkeln, darunter liegen Geschenke, und auf den
      Zweigen bleibt Schnee liegen. Ein Klick auf den Stern spielt „Stille Nacht“ als Glockenspiel, und der Baum leuchtet zur
      Musik.</p>
  
      <p>Schmücken Sie ihn nach Ihrem Geschmack, speichern Sie Ihre Looks als Profile – oder wählen Sie stattdessen einen Chanukka-Leuchter,
      Diwali-Lichter, Ramadan-Laternen oder Laternen zum Mondneujahr.</p>
  
      <ul>
        <li>Kugeln, Engel, Zuckerstangen, Glöckchen, Lametta und Geschenke zum Platzieren</li>
        <li>Jede Größe, bleibt, wo Sie sie hinstellen</li>
        <li>In 83 Sprachen verfügbar</li>
      </ul>
  ProjectLicense: LicenseRef-proprietary
  Url:
    homepage: https://www.budbrain.de/budbrain-software/
  Launchable:
    desktop-id:
    - jsfestivedesk.desktop
  Provides:
    binaries:
    - jsFestiveDesk
  Screenshots:
  - default: true
    caption:
      C: A decorated Christmas tree on your desktop
    thumbnails: []
    source-image:
      url: https://www.budbrain.de/budbrain-software/images/linux/jsfestivedesk_01-tree.png
      lang: C
  - caption:
      C: A Hanukkah menorah with glowing candles
    thumbnails: []
    source-image:
      url: https://www.budbrain.de/budbrain-software/images/linux/jsfestivedesk_02-hanukkah.png
      lang: C
  - caption:
      C: Everything at hand with a right click
    thumbnails: []
    source-image:
      url: https://www.budbrain.de/budbrain-software/images/linux/jsfestivedesk_03-menu.png
      lang: C
  - caption:
      C: Settings for every festival
    thumbnails: []
    source-image:
      url: https://www.budbrain.de/budbrain-software/images/linux/jsfestivedesk_04-settings.png
      lang: C
  - caption:
      C: Ramadan lanterns under a crescent moon
    thumbnails: []
    source-image:
      url: https://www.budbrain.de/budbrain-software/images/linux/jsfestivedesk_05-ramadan.png
      lang: C
  Releases:
  - version: 1.0.0
    unix-timestamp: 1796515200
    description:
      C: >-
        <p>First version.</p>
      de: >-
        <p>Erste Fassung.</p>
  ContentRating:
    oars-1.1: {}
---
