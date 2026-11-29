---
layout: app

permalink: /Dusty/
description: "Design, prepare and run CNC milling jobs"
license: "LicenseRef-proprietary"

icons:
  - Dusty/icons/128x128/dusty-desktop.png
screenshots:
- https://raw.githubusercontent.com/beber666/dusty-releases/main/captures/linux-1.png

authors:
  - name: "beber666"
    url: "https://github.com/beber666"

links:
  - type: GitHub
    url: beber666/dusty-releases
  - type: Download
    url: https://github.com/beber666/dusty-releases/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Dusty
    GenericName: CNC Milling
    GenericName[fr]: Fraisage CNC
    GenericName[es]: Fresado CNC
    GenericName[it]: Fresatura CNC
    GenericName[de]: CNC-Fräsen
    Comment: Design, prepare and run CNC milling jobs
    Comment[fr]: Dessiner, préparer l'usinage et piloter une fraiseuse CNC
    Comment[es]: Diseñar, preparar el mecanizado y controlar una fresadora CNC
    Comment[it]: Progettare, preparare la lavorazione e pilotare una fresatrice CNC
    Comment[de]: CNC-Fräsaufträge zeichnen, vorbereiten und ausführen
    Exec: dusty-desktop %F
    StartupWMClass: dusty-desktop
    Icon: dusty-desktop
    Terminal: false
    Categories: Graphics
    Keywords: CNC
    Keywords[es]: CNC
    Keywords[it]: CNC
    Keywords[de]: CNC
    MimeType: application/vnd.websolutis.dusty+zip
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|beber666|dusty-releases|latest|Dusty_*_amd64.AppImage.zsync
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

appdata:
  Type: desktop-application
  ID: com.websolutis.Dusty
  Name:
    C: Dusty
  Summary:
    fr: Dessiner, préparer l'usinage et piloter une fraiseuse CNC
    C: Design, prepare and run CNC milling jobs
    es: Diseñar, preparar el mecanizado y controlar una fresadora CNC
    it: Progettare, preparare la lavorazione e pilotare una fresatrice CNC
    de: CNC-Fräsaufträge zeichnen, vorbereiten und ausführen
  Description:
    fr: >-
      <p>Dusty prépare et pilote l&apos;usinage de vos pièces sur une fraiseuse CNC, du premier trait au dernier copeau. Gratuit,
      sans compte ni abonnement, sans publicité.</p>
  
      <p>Dessiner</p>
  
      <ul>
        <li>Formes, texte avec vos polices et polices monotrait, texte sur un chemin</li>
        <li>Édition des nœuds, booléens, décalages, tableaux, congés, encoches et dogbones</li>
        <li>Importe SVG, DXF, PDF, AI, EPS et HPGL, et vos projets existants ; exporte en SVG, PDF et DXF</li>
      </ul>
  
      <p>Préparer l&apos;usinage</p>
  
      <ul>
        <li>Profil avec tabs, poche et poche résiduelle, gravure en V, chanfrein, rainure à dégagements, perçage, alésage, surfaçage
      et dressage</li>
        <li>Entrées dans la matière, point de départ, ordre d&apos;usinage, changements d&apos;outil</li>
        <li>Bibliothèque d&apos;outils et calculateur d&apos;avances</li>
      </ul>
  
      <p>Vérifier avant de lancer</p>
  
      <ul>
        <li>Parcours d&apos;outil en vue de dessus et en 3D, pièce usinée simulée en 3D, durée estimée</li>
        <li>Contrôle avant envoi : course de la machine, rapides dans la matière, zéro pièce, sortie du brut, zones interdites</li>
      </ul>
  
      <p>Piloter la machine</p>
  
      <ul>
        <li>GRBL, grblHAL et FluidNC en USB ou en réseau ; Duet, Smoothieware et Marlin ; catalogue de 67 machines du commerce</li>
        <li>Prise d&apos;origine, déplacements, zéro pièce, palpage, capteur de longueur d&apos;outil, cadrage et essai à blanc</li>
        <li>Reprise d&apos;un job interrompu, positions et macros, console, journal des usinages, compteur d&apos;heures et
      rappels d&apos;entretien</li>
        <li>Mode Hub : la machine reliée à cet ordinateur partagée avec les autres appareils du réseau local</li>
        <li>L&apos;ARRÊT toujours visible, confirmation avant chaque démarrage de la broche ou de l&apos;usinage</li>
        <li>CNC virtuelle intégrée : tout essayer sans machine</li>
      </ul>
  
      <p>G-code et prise en main</p>
  
      <ul>
        <li>14 saveurs : GRBL, grblHAL, FluidNC, Mach3/Mach4, LinuxCNC, UCCNC, MASSO, Centroid, Duet, Marlin, Smoothieware…</li>
        <li>Huit projets d&apos;exemple prêts à usiner sur une CNC de type 3018, avec leurs tutoriels pas à pas</li>
        <li>Manuel intégré en français, anglais, espagnol, italien et allemand</li>
      </ul>
  
      <p>Sécurité</p>
  
      <p>Une fraiseuse CNC est une machine-outil : Dusty multiplie les garde-fous, mais gardez toujours l&apos;arrêt d&apos;urgence
      de la machine à portée de main.</p>
  
      <p>Machines en USB : votre compte doit faire partie du groupe dialout (sudo usermod -aG dialout $USER, puis fermer et
      rouvrir la session).</p>
    C: >-
      <p>Dusty prepares and runs the machining of your parts on a CNC router, from the first line to the last chip. Free, with
      no account, no subscription and no ads.</p>
  
      <p>Design</p>
  
      <ul>
        <li>Shapes, text in your own fonts and single-line fonts, text on a path</li>
        <li>Node editing, booleans, offsets, arrays, fillets, notches and dogbones</li>
        <li>Imports SVG, DXF, PDF, AI, EPS and HPGL, and your existing projects; exports SVG, PDF and DXF</li>
      </ul>
  
      <p>Prepare the toolpaths</p>
  
      <ul>
        <li>Profile with tabs, pocket and rest machining, V-carving, chamfer, dogbone slot, drilling, boring, facing and surfacing</li>
        <li>Lead-ins and ramps, start point, machining order, tool changes</li>
        <li>Tool library and feeds and speeds calculator</li>
      </ul>
  
      <p>Check before you start</p>
  
      <ul>
        <li>Toolpaths in top and 3D views, simulated machined part in 3D, estimated time</li>
        <li>Pre-flight check: machine travel, rapids through the material, work zero, leaving the stock, keep-out zones</li>
      </ul>
  
      <p>Run the machine</p>
  
      <ul>
        <li>GRBL, grblHAL and FluidNC over USB or the network; Duet, Smoothieware and Marlin; a catalog of 67 commercial machines</li>
        <li>Homing, jogging, work zero, probing, tool length setter, framing and dry run</li>
        <li>Resume an interrupted job, saved positions and macros, console, job log, hour counter and maintenance reminders</li>
        <li>Hub mode: the machine connected to this computer shared with the other devices on your local network</li>
        <li>STOP always in sight, confirmation before every spindle or job start</li>
        <li>Built-in virtual CNC: try everything without a machine</li>
      </ul>
  
      <p>G-code and getting started</p>
  
      <ul>
        <li>14 flavors: GRBL, grblHAL, FluidNC, Mach3/Mach4, LinuxCNC, UCCNC, MASSO, Centroid, Duet, Marlin, Smoothieware…</li>
        <li>Eight example projects ready to machine on a 3018-type CNC, with step-by-step tutorials</li>
        <li>Built-in user guide in English, French, Spanish, Italian and German</li>
      </ul>
  
      <p>Safety</p>
  
      <p>A CNC router is a machine tool: Dusty adds many safeguards, but always keep the machine&apos;s emergency stop within
      reach.</p>
  
      <p>USB machines: your account must be a member of the dialout group (sudo usermod -aG dialout $USER, then log out and
      back in).</p>
    es: >-
      <p>Dusty prepara y controla el mecanizado de tus piezas en una fresadora CNC, del primer trazo a la última viruta. Gratuito,
      sin cuenta ni suscripción, sin publicidad.</p>
  
      <p>Dibujar</p>
  
      <ul>
        <li>Formas, texto con tus fuentes y fuentes de un solo trazo, texto sobre un trazado</li>
        <li>Edición de nodos, booleanas, desfases, matrices, redondeos, muescas y dogbones</li>
        <li>Importa SVG, DXF, PDF, AI, EPS y HPGL, y tus proyectos existentes; exporta a SVG, PDF y DXF</li>
      </ul>
  
      <p>Preparar el mecanizado</p>
  
      <ul>
        <li>Contorneado con puentes, cajera y cajera residual, tallado en V, chaflán, ranura dogbone, taladrado, mandrinado,
      planeado y refrentado</li>
        <li>Entradas en el material, punto de partida, orden de mecanizado, cambios de herramienta</li>
        <li>Biblioteca de herramientas y calculadora de avances</li>
      </ul>
  
      <p>Comprobar antes de lanzar</p>
  
      <ul>
        <li>Trayectorias en vista superior y en 3D, pieza mecanizada simulada en 3D, tiempo estimado</li>
        <li>Comprobación previa: recorrido de la máquina, rápidos dentro del material, cero de pieza, salida del material en
      bruto, zonas prohibidas</li>
      </ul>
  
      <p>Controlar la máquina</p>
  
      <ul>
        <li>GRBL, grblHAL y FluidNC por USB o por red; Duet, Smoothieware y Marlin; catálogo de 67 máquinas comerciales</li>
        <li>Búsqueda de origen, desplazamientos, cero de pieza, palpado, sensor de longitud de herramienta, encuadre y prueba
      en vacío</li>
        <li>Reanudación de un trabajo interrumpido, posiciones y macros, consola, registro de mecanizados, contador de horas
      y recordatorios de mantenimiento</li>
        <li>Modo Hub: la máquina conectada a este ordenador, compartida con los demás dispositivos de la red local</li>
        <li>PARAR siempre visible, confirmación antes de cada arranque del husillo o del mecanizado</li>
        <li>CNC virtual integrada: pruébalo todo sin máquina</li>
      </ul>
  
      <p>G-code y primeros pasos</p>
  
      <ul>
        <li>14 dialectos: GRBL, grblHAL, FluidNC, Mach3/Mach4, LinuxCNC, UCCNC, MASSO, Centroid, Duet, Marlin, Smoothieware…</li>
        <li>Ocho proyectos de ejemplo listos para mecanizar en una CNC tipo 3018, con sus tutoriales paso a paso</li>
        <li>Manual integrado en francés, inglés, español, italiano y alemán</li>
      </ul>
  
      <p>Seguridad</p>
  
      <p>Una fresadora CNC es una máquina herramienta: Dusty multiplica las protecciones, pero ten siempre a mano la parada
      de emergencia de la máquina.</p>
  
      <p>Máquinas por USB: tu cuenta debe pertenecer al grupo dialout (sudo usermod -aG dialout $USER, y luego cerrar y volver
      a abrir la sesión).</p>
    it: >-
      <p>Dusty prepara e pilota la lavorazione dei tuoi pezzi su una fresatrice CNC, dal primo tratto all&apos;ultimo truciolo.
      Gratuito, senza account né abbonamento, senza pubblicità.</p>
  
      <p>Disegnare</p>
  
      <ul>
        <li>Forme, testo con i tuoi font e font a tratto singolo, testo su tracciato</li>
        <li>Modifica dei nodi, booleane, offset, serie, raccordi, tacche e dogbone</li>
        <li>Importa SVG, DXF, PDF, AI, EPS e HPGL, e i tuoi progetti esistenti; esporta in SVG, PDF e DXF</li>
      </ul>
  
      <p>Preparare la lavorazione</p>
  
      <ul>
        <li>Contornatura con ponticelli, tasca e tasca residua, intaglio a V, smusso, scanalatura dogbone, foratura, alesatura,
      spianatura e sfacciatura</li>
        <li>Ingressi nel materiale, punto di partenza, ordine di lavorazione, cambi utensile</li>
        <li>Libreria utensili e calcolatore degli avanzamenti</li>
      </ul>
  
      <p>Verificare prima di avviare</p>
  
      <ul>
        <li>Percorsi utensile in vista dall&apos;alto e in 3D, pezzo lavorato simulato in 3D, durata stimata</li>
        <li>Controllo preliminare: corsa della macchina, rapidi nel materiale, zero pezzo, uscita dal grezzo, zone vietate</li>
      </ul>
  
      <p>Pilotare la macchina</p>
  
      <ul>
        <li>GRBL, grblHAL e FluidNC via USB o in rete; Duet, Smoothieware e Marlin; catalogo di 67 macchine in commercio</li>
        <li>Ricerca dell&apos;origine, spostamenti, zero pezzo, tastatura, sensore lunghezza utensile, inquadratura e prova
      a vuoto</li>
        <li>Ripresa di un lavoro interrotto, posizioni e macro, console, registro delle lavorazioni, contaore e promemoria di
      manutenzione</li>
        <li>Modalità Hub: la macchina collegata a questo computer condivisa con gli altri dispositivi della rete locale</li>
        <li>Lo STOP sempre visibile, conferma prima di ogni avvio del mandrino o della lavorazione</li>
        <li>CNC virtuale integrata: prova tutto senza macchina</li>
      </ul>
  
      <p>G-code e primi passi</p>
  
      <ul>
        <li>14 dialetti: GRBL, grblHAL, FluidNC, Mach3/Mach4, LinuxCNC, UCCNC, MASSO, Centroid, Duet, Marlin, Smoothieware…</li>
        <li>Otto progetti di esempio pronti da lavorare su una CNC tipo 3018, con i loro tutorial passo passo</li>
        <li>Manuale integrato in francese, inglese, spagnolo, italiano e tedesco</li>
      </ul>
  
      <p>Sicurezza</p>
  
      <p>Una fresatrice CNC è una macchina utensile: Dusty moltiplica le protezioni, ma tieni sempre a portata di mano l&apos;arresto
      di emergenza della macchina.</p>
  
      <p>Macchine via USB: il tuo account deve far parte del gruppo dialout (sudo usermod -aG dialout $USER, poi chiudi e riapri
      la sessione).</p>
    de: >-
      <p>Dusty bereitet die Bearbeitung Ihrer Werkstücke auf einer CNC-Fräse vor und steuert sie, vom ersten Strich bis zum
      letzten Span. Kostenlos, ohne Konto, ohne Abo, ohne Werbung.</p>
  
      <p>Zeichnen</p>
  
      <ul>
        <li>Formen, Text mit Ihren Schriften und Einstrichschriften, Text auf Pfad</li>
        <li>Knotenbearbeitung, boolesche Operationen, Versätze, Anordnungen, Abrundungen, Kerben und Dogbones</li>
        <li>Importiert SVG, DXF, PDF, AI, EPS und HPGL sowie Ihre vorhandenen Projekte; exportiert SVG, PDF und DXF</li>
      </ul>
  
      <p>Bearbeitung vorbereiten</p>
  
      <ul>
        <li>Kontur mit Haltestegen, Tasche und Resttasche, V-Gravur, Fase, Dogbone-Nut, Bohren, Ausbohren, Planfräsen und Planen</li>
        <li>Eintauchstrategien, Startpunkt, Bearbeitungsreihenfolge, Werkzeugwechsel</li>
        <li>Werkzeugbibliothek und Vorschubrechner</li>
      </ul>
  
      <p>Vor dem Start prüfen</p>
  
      <ul>
        <li>Werkzeugwege in Draufsicht und 3D, in 3D simuliertes bearbeitetes Werkstück, geschätzte Dauer</li>
        <li>Vorabprüfung: Verfahrweg der Maschine, Eilgänge im Material, Werkstücknullpunkt, Verlassen des Rohteils, Sperrzonen</li>
      </ul>
  
      <p>Die Maschine steuern</p>
  
      <ul>
        <li>GRBL, grblHAL und FluidNC über USB oder Netzwerk; Duet, Smoothieware und Marlin; Katalog mit 67 handelsüblichen
      Maschinen</li>
        <li>Referenzfahrt, Verfahren, Werkstücknullpunkt, Antasten, Werkzeuglängensensor, Umrahmung und Trockenlauf</li>
        <li>Fortsetzen eines unterbrochenen Auftrags, Positionen und Makros, Konsole, Bearbeitungsprotokoll, Betriebsstundenzähler
      und Wartungserinnerungen</li>
        <li>Hub-Modus: die an diesem Computer angeschlossene Maschine, mit den anderen Geräten im lokalen Netzwerk geteilt</li>
        <li>STOPP immer sichtbar, Bestätigung vor jedem Start der Spindel oder der Bearbeitung</li>
        <li>Integrierte virtuelle CNC: alles ohne Maschine ausprobieren</li>
      </ul>
  
      <p>G-Code und Einstieg</p>
  
      <ul>
        <li>14 Dialekte: GRBL, grblHAL, FluidNC, Mach3/Mach4, LinuxCNC, UCCNC, MASSO, Centroid, Duet, Marlin, Smoothieware…</li>
        <li>Acht bearbeitungsfertige Beispielprojekte für eine CNC vom Typ 3018, mit Schritt-für-Schritt-Anleitungen</li>
        <li>Integriertes Handbuch auf Französisch, Englisch, Spanisch, Italienisch und Deutsch</li>
      </ul>
  
      <p>Sicherheit</p>
  
      <p>Eine CNC-Fräse ist eine Werkzeugmaschine: Dusty bietet viele Schutzmechanismen, aber halten Sie den Not-Halt der Maschine
      immer in Reichweite.</p>
  
      <p>Maschinen über USB: Ihr Konto muss zur Gruppe dialout gehören (sudo usermod -aG dialout $USER, dann ab- und wieder
      anmelden).</p>
  ProjectLicense: LicenseRef-proprietary
  Categories:
  - Graphics
  - Engineering
  Keywords:
    C:
    - CNC
    - router
    - milling
    - CAM
    - CAD
    - GRBL
    - G-code
    - toolpath
    - V-carving
    - fraisage
    - fresado
    - fresatura
    - Fräsen
    - usinage
    - mecanizado
    - lavorazione
    - Bearbeitung
    - défonceuse
    - fresadora de mano
    - rifilatore
    - Oberfräse
  Url:
    homepage: https://dusty.websolutis.com/
    bugtracker: https://dusty.websolutis.com/support/
    help: https://dusty.websolutis.com/support/
  Launchable:
    desktop-id:
    - Dusty.desktop
  Screenshots:
  - default: true
    caption:
      fr: Dessinez vos pièces
      C: Design your parts
      es: Dibuja tus piezas
      it: Disegna i tuoi pezzi
      de: Zeichnen Sie Ihre Werkstücke
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/beber666/dusty-releases/main/captures/linux-1.png
      lang: C
  - caption:
      fr: Opérations d'usinage et leurs parcours d'outil
      C: Machining operations and their toolpaths
      es: Operaciones de mecanizado y sus trayectorias
      it: Operazioni di lavorazione e i loro percorsi utensile
      de: Bearbeitungsoperationen und ihre Werkzeugwege
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/beber666/dusty-releases/main/captures/linux-2.png
      lang: C
  - caption:
      fr: La pièce usinée simulée en 3D
      C: The machined part simulated in 3D
      es: La pieza mecanizada simulada en 3D
      it: Il pezzo lavorato simulato in 3D
      de: Das in 3D simulierte bearbeitete Werkstück
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/beber666/dusty-releases/main/captures/linux-3.png
      lang: C
  - caption:
      fr: Pilotez votre CNC, ou la CNC virtuelle intégrée
      C: Run your CNC, or the built-in virtual CNC
      es: Controla tu CNC, o la CNC virtual integrada
      it: Pilota la tua CNC, o la CNC virtuale integrata
      de: Steuern Sie Ihre CNC oder die integrierte virtuelle CNC
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/beber666/dusty-releases/main/captures/linux-4.png
      lang: C
  - caption:
      fr: Projets d'exemple et leurs tutoriels
      C: Example projects with their tutorials
      es: Proyectos de ejemplo y sus tutoriales
      it: Progetti di esempio e i loro tutorial
      de: Beispielprojekte und ihre Anleitungen
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/beber666/dusty-releases/main/captures/linux-5.png
      lang: C
  Releases:
  - version: 1.1.0
    unix-timestamp: 1793404800
    description:
      fr: >-
        <p>Nouvel écran d&apos;accueil et présentation, zones interdites, compteur d&apos;heures et rappels d&apos;entretien,
        raccourcis des macros, pilotage Duet, Smoothieware et Marlin, mode Hub.</p>
      C: >-
        <p>New welcome screen and tour, keep-out zones, hour counter and maintenance reminders, macro shortcuts, Duet, Smoothieware
        and Marlin live control, Hub mode.</p>
  ContentRating:
    oars-1.1: {}
---
