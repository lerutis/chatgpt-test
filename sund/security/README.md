# Säkerhetsgranskning av Sund 0.12

Granskad 29 december 2026. **Kör inte en flaggad kopia medan larmet utreds.** Defender har identifierat Sund.exe i ett nedladdat ZIP-arkiv. Vi saknar Microsofts bedömning. En post för ZIP-filen bevisar inte att den körande kopian stoppades eller att Discord kopplades ned.

## Rapport till Microsoft

1. Öppna Windows Security → Protection history. Läs det exakta hotnamnet på den post som gäller Sund 0.12. Följ anvisningarna för eventuella ofullständiga åtgärder.
2. [Defender-report.ps1](Defender-report.ps1) är en valfri lokal läsning av historiken. Granska skriptet och kör det från PowerShell på den berörda datorn med behörighet att läsa Defender. Skriptet filtrerar bort fullständiga sökvägar och nedladdningslänkar. Det skickar inget och ändrar inga skyddsinställningar. Dagens signaturversion kan skilja sig från den vid larmet.
3. Använd [Microsofts granskningsportal](https://www.microsoft.com/en-us/wdsi/filesubmission) och välj Software developer och Microsoft Defender Antivirus för en misstänkt felklassning. [Engelskt underlag](Microsoft-review.txt) innehåller produkt, kontrollsummor och testresultat. Fyll i det matchande hotnamnet separat. Dela inga token, privata RSS-länkar, webbläsarprofiler eller state.bin.
4. Använd originalfilen för analys i en avskild granskningsmiljö om den finns tillgänglig. Återställ inte en karantänlagd fil för detta. Skicka inte en ombyggd eller signerad ersättare. Ingen fil har skickats till Microsoft av projektet vid denna granskning.

## Kontroller av det publicerade paketet

- [Källversion 535e86d](https://github.com/lerutis/chatgpt-test/tree/535e86d25a0d08df66e5e2cc24d9014f94afb106/sund) matchade alla 40 jämförda filer i src och installationsskripten i paketet. go mod verify godkändes.
- Ombyggnad med Go 1.26.5 och byggskriptets Windows-flaggor gav byteidentisk Sund.exe. Kontrollsummorna står i [underlaget](Microsoft-review.txt).
- Transmission-daemon och de fyra medföljande DLL-filerna matchade binärerna i den officiella 4.1.5-installationsfilen. MSI-filens SHA-256 var 207d227441a3a2109b9ab8497465a356aaea24a2dda59774165f30995176ae29.
- [Separat Defender-skanning](https://github.com/lerutis/chatgpt-test/actions/runs/52492922417) fann inget i de extraherade mapparna med version 1.469.17.0. Uppdateringsförsöket gav ett fel. Testet återskapade inte användarens nedladdning eller ett dygns drift.

## Iakttagelser och åtgärder

- **Byggmiljö.** govulncheck v1.11.0 för Windows amd64 rapporterade 21 kända problem i anropade delar av standardbiblioteket för Go 1.26.5. Med 1.26.12 och samma programkod rapporterades noll anropade problem. Det fanns fortfarande träffar i ett importerat paket och 17 på modulnivå där verktyget inte fann anrop. Statisk analys visar varken att något utnyttjats eller varför Defender larmade. Uppdateringen av go.mod gäller kommande byggen. Den publicerade 0.12 är oförändrad.
- **LAN.** lan.go och mobile.go ger alla på valt nät möjlighet att styra kön, radera data och välja skrivbara mål. HTTP är okrypterat. Stäng av LAN under utredningen. Före bred distribution bör hämtningar begränsas till valda bibliotek och radering kräva separat behörighet.
- **Lokala hemligheter.** main.go och platform_windows.go använder DPAPI för sparade inställningar, men lokalt API och access.key kräver att datorns användare och filrättigheter är betrodda. WebView2 har separata inloggningsprofiler. Dessa ska aldrig följa med en felrapport.
- **Start och uppackning.** standalone_windows.go använder en medföljande motor, separat profil och lokal RPC. media.go använder en begränsad temporär rot och har gränser för arkiv. 7-Zip kan också hämtas från PATH. Kontrollera programmapp och sökvägar innan tjänstedrift. Genomgången omfattade inte fullständig analys av alla tredjepartsbibliotek.
- **Discord.** index.html visar det senaste lyckade värdet när hämtning av status misslyckas. Ansluten är därför ingen aktuell bekräftelse vid Failed to fetch. En korrelation med lokal historik, processloggar och tidpunkt krävs.

## Förberedelse för kodsignering

En ny, granskad version behöver en verifierad utgivare och ett betrott kodsigneringscertifikat. Håll privata nycklar utanför repot. Använd en skyddad signeringstjänst eller ett hårdvaruskyddat certifikat. Låt det nu flaggade paketet vara oförändrat.

[Verify-Publisher.ps1](Verify-Publisher.ps1) kontrollerar inbäddad Authenticode-signatur, giltig status, tidsstämpel och SHA-256 för förväntat utgivarcertifikat. Ange det offentliga certifikatets SHA-256 från en oberoende betrodd källa i GitHub-variabeln SUND_PUBLISHER_CERT_SHA256. En signatur bekräftar utgivare och integritet. Den ersätter inte Microsofts granskning.

Innan en signerad version publiceras behöver den valda signeringstjänsten anslutas efter kompilering och före paketering. Räkna då om både SHA256.txt och SHA256SUMS.txt. Testa positiv verifiering med utgivarens certifikat. Signerade versioner kräver godkänd verifiering. Utan konfigurerat certifikat kan en uttryckligen begärd testversion publiceras med märkningen Osignerad testversion genom att inleda publiceringscommitten på main med `[sund-publish]`. Då krävs status NotSigned, godkänt Windows-test och godkänd Defender-kontroll. Befintliga versioner skrivs aldrig över. Efter kontroll av den publicerade ZIP-filen uppdateras länken i sund/README.md. Det skapar inga certifikat, hanterar inga privata nycklar och signerar ännu inga filer.
