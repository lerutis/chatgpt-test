# ◈ Deployr · Windows 11 över nätverket

**F12, en kopp kaffe och förhoppningsvis ett USB-minne mindre i tvättmaskinen.**

## Installera på Plex-servern

Öppna sidan i webbläsaren på Windows-datorn du fjärrstyr. Installera båda Microsoft-paketen i ordning. Behåll standardmapparna.

1. **[Hämta Windows ADK](https://go.microsoft.com/fwlink/?linkid=2289980)**  
   Välj **Deployment Tools** i installationsguiden. Övriga komponenter kan du välja bort.
2. **[Hämta Windows PE-tillägget](https://go.microsoft.com/fwlink/?linkid=2289981)**  
   Installera **Windows Preinstallation Environment (Windows PE)** när steg 1 är klart.
3. **[Hämta Windows 11 x64-ISO](https://www.microsoft.com/sv-se/software-download/windows11)**  
   Hoppa över detta om du redan har en ISO. Lägg filen i Deployrs mapp `ISO`.

[Microsofts installationsguide och uppdateringar för ADK 10.1.26100.9457](https://learn.microsoft.com/sv-se/windows-hardware/get-started/adk-install)

Om **Bygg startmiljö** visar *Missing* även efter steg 1 och 2, leta efter den saknade filens sökväg i `Data\Deployr.log`. Du behöver inte starta några PowerShell-skript manuellt.

> Om webbläsaren eller virusskyddet blockerar Deployr, låt filen vara blockerad tills varningen är utredd.

[Hämta testversionen](https://github.com/lerutis/chatgpt-test/releases/tag/deployr-v0.3.2) · [Se hur den byggs](https://github.com/lerutis/chatgpt-test/actions/workflows/deployr.yml) · [MIT](LICENSE)

Deployr körs bredvid Plex på en Windows-dator. Du väljer Windows-utgåva och favoritprogram i webbläsaren. Laptopen hämtar installationsfilerna över kabel. Din router fortsätter dela ut adresser.

> **0.3.2 är en osignerad labbversion.** Börja med en tom UEFI-VM. Hela kedjan med fysisk PXE, Secure Boot, ADK och installation behöver verifieras. Gör backup före skarpt test. **Bekräftelsen på klienten raderar hela disken, inklusive återställningspartitioner.** Om nätet dör efter raderingen är gamla Windows redan borta.

## Är den klar snart?

Om konsolen i en äldre version har pausats av textmarkering kan du trycka Esc i det svarta fönstret. Från 0.3.2 köas konsolrader separat så att en blockerad konsol inte låser webbsidan. När kön är full visas inte alla rader i konsolen. Byggloggen i Data/Deployr.log fortsätter skrivas. Starta aldrig två byggen samtidigt i samma mapp.

Efter sista WinPE-paketet räknar Deployr filerna i hela Drivers, packar dem och beräknar SHA-256 för install.wim och drivers.zip. Webbpanelen visar filantal vid packning, bearbetad datamängd, medelhastighet och ungefärlig återstående tid för aktuellt steg. GB avser källdata vid packning. ZIP-filen blir normalt mindre. Under packningen heter den drivers.zip.part. Nästa steg visas när det börjar, även när DISM inte anger någon procentsats. Låt bygget slutföras innan du stänger programmet. Du kan ladda om webbsidan under tiden.

## Lokalt konto på laptopen

**1 – Jag har inget internet** är förvalt på nya profiler. I WinPE visas valet på måldatorn innan du bekräftar diskradering. Enter väljer profilens förval, 1 begär lokalt konto och 2 ger Windows vanliga kontoguide. Raderingskoden krävs fortfarande. Låt nätverkskabeln sitta kvar tills datorn startar om.

Val 1 skriver två dokumenterade inställningar i Windows svarsfilsfas oobeSystem, [HideOnlineAccountScreens](https://learn.microsoft.com/windows-hardware/customize/desktop/unattend/microsoft-windows-shell-setup-oobe-hideonlineaccountscreens) och [HideWirelessSetupInOOBE](https://learn.microsoft.com/windows-hardware/customize/desktop/unattend/microsoft-windows-shell-setup-oobe-hidewirelesssetupinoobe). Windows hanterar användarnamn och lösenord på datorn. Inget konto skapas på servern. Deployr stänger inte av nätverkskortet. Valet finns i Deployrs meny. Vilka skärmar Windows själv visar varierar mellan utgåvor och versioner. Börja med en ren Enterprise LTSC-ISO. Testa först i VM. Använd vanliga guiden för anpassade avbilder som redan har en svarsfil.

## Uppdateringar utan internet

Lägg valfria officiella x64-paket från [Microsoft Update Catalog](https://www.catalog.update.microsoft.com/) i Patches bredvid EXE-filen. Välj exempelvis en kumulativ säkerhetsuppdatering och en .NET-uppdatering för rätt version och arkitektur. Kontrollera KB-artikelns förkrav. Använd bokstäver A–Z, siffror, bindestreck, mellanslag, punkt och understreck i namnet. Börja med en siffra så att nödvändiga [kontrollpunkter](https://learn.microsoft.com/windows/deployment/update/catalog-checkpoint-cumulative-updates) hamnar först, exempelvis 01-, 02- och 03-.

Öppna **Uppdateringar utan internet** och kryssa i paketen. DISM behandlar dem i listans ordning på den exporterade Windows-kopian före nätstart. Din ISO förblir oförändrad. Bygg om även när du ersätter en fil med samma namn. Inga uppdateringar hämtas automatiskt. Vid paketfel stoppas bygget. Granska Data/Deployr.log.

## Skrivbord och integritet

Vid första inloggningen kan du välja kompakt vy, dolda filer, full sökväg i titelraden och Den här datorn som startvy. Du kan dölja sökrutan och Widgets, stänga av reklam-ID och spelinspelning samt minska förslag. Valen gäller aktuell användare. Effekten beror på Windows-version, policy och installerade funktioner. Om internet saknas, välj **Rent** för att avmarkera WinGet-programmen.

## Uppgradera från tidigare versioner

Avsluta den gamla appen efter att DISM har avslutats. Packa upp i en ny tom mapp. Flytta bara ISO och Drivers. Bygg på nytt. Kör Deployr.exe som administratör. Programmet kör PowerShell självt. build.ps1 kräver en sparad profil, client.ps1 är endast för WinPE och finish.ps1 är för måldatorn.

## Första kvällen

1. Använd en Windows x64-server med en privat, stabil IPv4-adress. Installera [Windows ADK med Deployment Tools och separat WinPE-tillägg](https://learn.microsoft.com/windows-hardware/get-started/adk-install) för Windows 11 x64 i standardmappen. Använd en uppdaterad ADK med stöd för /bootex. Räkna med 30 GB ledigt plus drivrutiner. Ladda ned en [officiell Windows 11-ISO](https://www.microsoft.com/software-download/windows11), gärna svensk.
2. Packa upp ZIP i en egen administratörsskyddad mapp på NTFS, exempelvis C:\Deployr. Undvik delade eller skrivbara mappar. Kontrollera ZIP med Get-FileHash mot SHA256SUMS.txt. Kör Deployr.exe som administratör. Håll konsolen öppen. Kontrollpanelen är lokal på http://127.0.0.1:8787/.
3. Lägg ISO-filen i ISO. Välj LAN-adress och klicka **Visa utgåvor**. Läs index i loggen. Index 1 kan mycket väl vara Home. Windows Pro uppstår tyvärr inte genom positivt tänkande.
4. Välj index och program. Lägg vid behov till INF-drivrutiner enligt nedan. Klicka **Bygg startmiljö**. Första bygget hämtar [signerad iPXE](https://ipxe.org/secboot) och [wimboot](https://github.com/ipxe/wimboot) från respektive projekts senaste GitHub-release. Händelser visas löpande. Vid fel finns hela loggen i Data/Deployr.log. Leta efter ERROR och stegnamnet. Dela bara den relevanta delen utan privata sökvägar. Bygg om vid ändrad IP, ISO, drivrutin eller profil. Stäng aldrig av under DISM-montering.
5. Klicka **Starta PXE** på ett isolerat testnät med befintlig DHCP. Tillåt Deployr.exe i Windows-brandväggen enbart för det privata testnätet. Inkommande UDP 67, 69, 4011 och TCP 8788 används. TFTP svarar från dynamisk UDP-port. Ingen portvidarebefordran. Stäng med Ctrl+C efter sista installationen. Starta om appen för att ändra ett aktivt bygge.

## Första provet kostar noll diskar

Skapa en tom generation 2-VM med UEFI, TPM 2.0, minst 8 GB RAM, en tom 100 GB virtuell disk och anslutning till testnätet. Montera Data/Deployr.iso, välj DVD som tillfällig startenhet och håll servern igång. ISO:n startar bara WinPE. Resten hämtas från servern.

När modell, utgåva, serveradress och disk visas, **tryck Enter utan att skriva något**. Då stoppas flödet före DiskPart. Skriv wpeutil shutdown för att stänga av. Prova därefter F12 → UEFI IPv4 via kabel på samma sätt. Du kan också skriva reserv-ISO:n till ett separat USB med ett lämpligt verktyg. Det raderar USB-minnet.

## När du faktiskt vill installera

Anslut laddaren. Koppla bort externa diskar. Kontrollera säkerhetskopian, exakt modell, serienummer och storlek. Klienten kräver en enda synlig intern disk av en godkänd busstyp och minst 64 GiB. Fel eller tom kod avbryter. **Skriv bara den visade RADERA-koden på en disk som får tömmas helt.**

Deployr skapar GPT, EFI, MSR, Windows och återställningspartition, hämtar WIM och drivrutiner, kontrollerar SHA-256, kör DISM och BCDBoot och startar om. Använd engångsstart för att slippa en ny F12-runda. Välj Windows Boot Manager vid behov. Slutför Windows vanliga kontoguide. Du behöver en giltig licens och kompatibel hårdvara.

Vid första administratörsinloggningen körs finish.ps1. Hemma, Gaming och Rent väljer programpaket. Kryssrutorna för Windows är separata. WinGet accepterar villkoren för valda paket och kan visa UAC. Internet och App Installer behövs. Windows Update-valet öppnar inställningarna. Kontrollera uppdateringar själv. Loggen ligger i %TEMP%\Deployr.log. Vid sen WinGet-registrering kan du köra C:\Deployr\finish.ps1 igen via PowerShell. Vissa skrivbordsval syns efter utloggning.

## Drivrutiner utan gissningslek

| Mapp | Vad hamnar där? |
| --- | --- |
| Drivers/WinPE | Ethernet, USB-C-nätverk och lagring som behövs redan vid start. Installeras också i Windows. |
| Drivers/Common | Signerade INF-paket som passar alla dina datorer. |
| Drivers/Modellnamn | Paket för exakt modell från Win32_ComputerSystem.Model. |

Kör export.ps1 som administratör i en tom mapp på en fungerande dator. Kopiera modellmappen som skapas till Drivers på servern. Skriptet exporterar tredjepartsdrivrutiner ur Driver Store, inklusive tillhörande filer. Behåll mappstrukturen. Packa upp CAB och ZIP själv. OEM-appar och BIOS ingår inte. Hela Drivers skickas till varje klient. Lägg aldrig andra filer eller hemligheter där.

## När F12 bara ger dig en svart skärm

| Symtom | Prova detta |
| --- | --- |
| Inget alls i loggen | Kontrollera kabel, UEFI Network Stack, PXE-kompatibel adapter, brandvägg och samma VLAN. Inget DHCP-relä stöds. |
| Port upptagen | Stoppa konkurrerande PXE-program. Stäng inte av routerns DHCP. |
| Security Violation | Firmware måste lita på signerad tredjeparts-UEFI för iPXE. Prova Microsofts WinPE-reserv-ISO med rätt CA för datorn. /bootex gäller reservmediet och installerad boot manager. Det ändrar inte firmware. |
| Ingen SSD | Lägg rätt VMD/RST-drivrutin i Drivers/WinPE och bygg om. |
| Fel hash | Kontrollera nät och lagring. Använd aktuell reserv-ISO och ett komplett nytt bygge. |
| Ingen klientstatus efter filöverföring | Serverloggen visar förfrågningar, inte en verifierad installationsprocent. Läs klientens konsol. |

## Öppet bygge och gränser

Servern använder Go-standardbiblioteket, ingen extern databas eller molninloggning. Bygg från deployr-mappen med Go enligt go.mod.

~~~powershell
go test ./...
go build -buildvcs=false -trimpath -ldflags="-s -w" -o Deployr.exe .
~~~

Den här versionen har en profil och körs i förgrunden. Ingen fjärradmin, automatisk OEM-hämtning, BIOS-flashning, BitLocker-hantering eller helautomatisk kontoguide. Testa helst en klient i taget. Använd bara ett separat betrott nät. ProxyDHCP lyssnar på alla kort för initial broadcast. Undvik flera aktiva LAN. TFTP och HTTP saknar autentisering och kryptering. Alla i subnätet kan hämta installationsmaterialet. Hashvärden i WinPE upptäcker filfel men autentiserar inte själva nätstarten. Secure Boot gör inte HTTP säkert.

MIT-licensen omfattar Deployrs egen kod. Go, iPXE, wimboot, Microsofts verktyg, Windows, program och drivrutiner har egna licenser. De lokala installationsfilerna ingår inte i repot. Skicka gärna en issue med modell, adapter och sista fungerande steg. Maskera serienummer, MAC-adresser och privata nätuppgifter. Bonuspoäng om du även berättar vilken kopp kaffe som hann kallna.

