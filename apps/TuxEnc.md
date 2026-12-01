---
layout: app

permalink: /TuxEnc/
description: "Convert, rename and organise several videos at once"
license: "GPL-3.0-or-later"

icons:
  - TuxEnc/icons/256x256/tuxenc.png
screenshots:
- https://raw.githubusercontent.com/Mortinner/TuxEnc/main/docs/capturas/tienda/1-cola.png

authors:
  - name: "Mortinner"
    url: "https://github.com/Mortinner"

links:
  - type: GitHub
    url: Mortinner/TuxEnc
  - type: Download
    url: https://github.com/Mortinner/TuxEnc/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: TuxEnc
    GenericName: Video Transcoder
    GenericName[es]: Transcodificador de vídeo
    Comment: Convert, rename and organise several videos at once
    Comment[es]: Convierte, renombra y ordena varios vídeos a la vez
    Exec: tuxenc %F
    Icon: tuxenc
    Terminal: false
    Categories: AudioVideo
    StartupWMClass: tuxenc
    X-AppImage-Version: 1.3.9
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
    X-AppImage-Payload-License: GPL-3.0

appdata:
  Type: desktop-application
  ID: io.github.tuxenc
  Name:
    C: TuxEnc
  Summary:
    C: Convert, rename and organise several videos at once
    es: Convierte, renombra y ordena varios vídeos a la vez
  Description:
    C: >-
      <p>TuxEnc is a personal project. When I moved from Windows to Linux for good, I missed being able to convert several videos
      at the same time, using the graphics card, so the queue would go faster. So I decided to do something about it. I tried
      several scripts, but it all felt very tedious and I didn&apos;t have time to program, so one day I gave it a go with AI
      (Claude) to build a program that did what I needed, and the result surprised me. That&apos;s how TuxEnc was born.</p>
  
      <p>Then I added renaming for TV shows and movies and organising them in the media library. All in one, but choosing what
      to do each time: only convert, only rename, rename and move into the library, or everything at once. With a single program
      I could do, easily and comfortably, what I used to do with several (one to rename, another to convert…).</p>
  
      <p>Once I had tested it, I gave it to a friend who also has a media library. He told me it was great, that he no longer
      needed several programs, and that I should share it with the community so more people could do everything with just one.</p>
  
      <p>So here I am, releasing it under the GPL v3, following the philosophy and principles of Richard Stallman and the FSF:
      anyone can use it, study it, change it and share it, and enjoy something simple, easy and comfortable. Without them, our
      wonderful GNU/Linux world wouldn&apos;t exist. Thank you, Richard, for so much in exchange for so little.</p>
  
      <p>Let me introduce TuxEnc, our encoder penguin (Tux):</p>
  
      <ul>
        <li>Several conversions at once, with the CPU and GPU encoders your computer supports (NVIDIA, AMD and Intel)</li>
        <li>H.264, H.265, AV1 and VP9, in MKV, MP4 or WebM</li>
        <li>Audio and subtitle tracks picked by your preferred languages</li>
        <li>Videos that are already small are not compressed again</li>
        <li>Identifies movies and episodes with TMDB, TheTVDB, TVmaze and IMDb and renames them into the library, with undo</li>
        <li>A history of every file renamed or converted, and where it went</li>
        <li>Imports HandBrake presets</li>
        <li>Never overwrites the original files</li>
      </ul>
  
      <p>Interface in English and Spanish, with more languages coming later. FFmpeg is included, nothing else to install.</p>
    es: >-
      <p>TuxEnc es un proyecto personal. Cuando me pasé definitivamente de Windows a Linux, eché en falta poder convertir varios
      vídeos a la vez, aprovechando la tarjeta gráfica, para que la cola de espera fuera más rápida. Así que decidí hacer algo
      al respecto. Probé con varios scripts, pero todo me resultaba muy tedioso y no tenía tiempo para programar, así que un
      día me animé a probar con la IA (Claude) a hacer un programa con lo que yo necesitaba, y el resultado me sorprendió. Así
      nació TuxEnc.</p>
  
      <p>Después le añadí el renombrado de series y películas y la organización en la biblioteca multimedia. Todo en uno, pero
      eligiendo qué hacer en cada momento: solo convertir, solo renombrar, renombrar y colocar en la biblioteca, o todo a la
      vez. Con un solo programa podía hacer, de forma sencilla y muy cómoda, lo que antes hacía con varios (uno para renombrar,
      otro para convertir…).</p>
  
      <p>Cuando ya lo tenía probado, se lo pasé a un amigo que también tiene biblioteca multimedia. Me dijo que era genial,
      que ya no necesitaba varios programas, y que lo compartiera con la comunidad para que más gente pudiera hacerlo todo con
      uno solo.</p>
  
      <p>Y aquí estoy, publicándolo con licencia GPL v3, siguiendo la filosofía y los principios de Richard Stallman y la FSF:
      que cualquiera pueda usarlo, estudiarlo, modificarlo y compartirlo, y disfrutar de algo sencillo, fácil y cómodo. Sin
      ellos, nuestro maravilloso mundo GNU/Linux no existiría. Gracias, Richard, por tanto a cambio de tan poco.</p>
  
      <p>Os presento a TuxEnc, nuestro pingüino transcodificador (Tux):</p>
  
      <ul>
        <li>Varias conversiones a la vez, con los codificadores de CPU y de GPU que admita el equipo (NVIDIA, AMD e Intel)</li>
        <li>H.264, H.265, AV1 y VP9, en MKV, MP4 o WebM</li>
        <li>Pistas de audio y subtítulos elegidas según los idiomas preferidos</li>
        <li>Los vídeos que ya ocupan poco no se vuelven a comprimir</li>
        <li>Identifica películas y capítulos con TMDB, TheTVDB, TVmaze e IMDb y los renombra en la biblioteca, con opción de
      deshacer</li>
        <li>Un historial de cada archivo renombrado o convertido y de adónde fue</li>
        <li>Importa presets de HandBrake</li>
        <li>Nunca sobrescribe los archivos originales</li>
      </ul>
  
      <p>Interfaz en inglés y español, y más adelante se irán añadiendo más idiomas. Incluye FFmpeg, no hace falta instalar
      nada más.</p>
  ProjectLicense: GPL-3.0-or-later
  Categories:
  - AudioVideo
  - Video
  Url:
    homepage: https://github.com/Mortinner/TuxEnc
    bugtracker: https://github.com/Mortinner/TuxEnc/issues
  Launchable:
    desktop-id:
    - tuxenc.desktop
  Screenshots:
  - default: true
    caption:
      C: Several videos converting at once, each one already identified
      es: Varios vídeos convirtiéndose a la vez, cada uno ya identificado
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/Mortinner/TuxEnc/main/docs/capturas/tienda/1-cola.png
      lang: C
  - caption:
      C: Pick the right show and episode when the file name isn't enough
      es: Elige la serie y el episodio correctos cuando el nombre no basta
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/Mortinner/TuxEnc/main/docs/capturas/tienda/2-identificar.png
      lang: C
  - caption:
      C: Conversion settings with plain-language explanations
      es: Ajustes de conversión explicados de forma sencilla
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/Mortinner/TuxEnc/main/docs/capturas/tienda/3-ajustes-conversion.png
      lang: C
  - caption:
      C: History of every file renamed or converted
      es: Historial de cada archivo renombrado o convertido
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/Mortinner/TuxEnc/main/docs/capturas/tienda/4-historial.png
      lang: C
  - caption:
      C: 'About: versions, hardware support and data sources'
      es: 'Acerca de: versiones, aceleración por hardware y fuentes de datos'
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/Mortinner/TuxEnc/main/docs/capturas/tienda/5-acerca-de.png
      lang: C
  Releases:
  - version: 1.3.9
    unix-timestamp: 1795910400
  - version: 1.3.8
    unix-timestamp: 1795910400
  - version: 1.3.7
    unix-timestamp: 1795824000
  - version: 1.3.6
    unix-timestamp: 1795651200
  - version: 1.3.5
    unix-timestamp: 1795305600
  - version: 1.3.4
    unix-timestamp: 1795305600
  - version: 1.3.3
    unix-timestamp: 1795219200
  - version: 1.3.2
    unix-timestamp: 1795219200
  - version: 1.3.1
    unix-timestamp: 1795132800
  - version: 1.3.0
    unix-timestamp: 1795132800
  - version: 1.2.7
    unix-timestamp: 1795132800
  - version: 1.2.6
    unix-timestamp: 1795132800
  - version: 1.2.5
    unix-timestamp: 1795132800
  - version: 1.2.4
    unix-timestamp: 1795132800
  - version: 1.2.3
    unix-timestamp: 1795046400
  - version: 1.2.2
    unix-timestamp: 1794960000
  - version: 1.2.1
    unix-timestamp: 1794960000
  - version: 1.2.0
    unix-timestamp: 1794960000
  - version: 1.1.0
    unix-timestamp: 1794960000
  - version: 1.0.2
    unix-timestamp: 1794960000
  - version: 1.0.1
    unix-timestamp: 1794960000
  - version: 1.0.0
    unix-timestamp: 1794873600
  ContentRating:
    oars-1.1: {}
---
