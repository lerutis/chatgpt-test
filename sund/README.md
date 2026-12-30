# Sund

Fristående svensk torrentklient för Windows med RSS, automatisk uppackning och valfri Plex-koppling. Samma program styr en lokal dator eller en fjärrserver.

## Ladda ner Sund för Windows x64

<!-- sund-download -->
[Hämta Sund 0.15 för Windows x64 (ZIP)](https://github.com/lerutis/chatgpt-test/releases/download/sund-v0.15.0/Sund-0.15-Windows-x64.zip) · Osignerad testversion · [Filer och kontrollsummor](https://github.com/lerutis/chatgpt-test/releases/tag/sund-v0.15.0)
<!-- /sund-download -->

> [!WARNING]
> Defender har flaggat tidigare versioner av Sund, bland annat 0.9 och 0.12. Orsaken utreds. Om Defender varnar, låt filen ligga i karantän. [Säkerhetsgranskning och underlag för Microsoft](security/README.md).

[Installationsguide](LAS-MIG.txt) · [Versionshistorik](CHANGELOG.md)

Packa upp hela ZIP-filen och starta **Sund.exe**. Mappen **engine** måste ligga kvar bredvid programmet. Sund startar och stoppar sin egen Transmission-motor. Den har en egen kö och kräver ingen separat installation.

**Vid uppgradering** behåll Sunds datamapp och använd samma Windows-konto. Torrents i externa Transmission ligger kvar där. Undvik att båda programmen skriver till samma filer. För tjänsteläge ska även mappen engine kopieras vid uppdatering.

**Mobil på hemnätet** · Välj Inställningar → Transmission-app på LAN → Aktivera LAN. Välj hemnät om servern har flera nät. Ange serverns IP i appen, port 9287, SSL av och inloggning av. Standardvägen är `/transmission/rpc`. Alla på valt subnät kan styra kön och ta bort filer. Trafiken är okrypterad. Aktivera bara på ett betrott nät.

## Sund Connect · Chrome och Edge

**[Installera Sund Connect steg för steg](DISCORD.md#sund-connect)**

Tillägget finns i mappen `connect` i Windows-paketet från 0.14. Välj sajter i webbläsaren, koppla under **Sajter** på servern och välj **Kontrollera och aktivera**. Sök direkt från Sund eller Discord. RSS-arkivet sparar upp till 20 000 poster per flöde.

## Tidigare versioner

<!-- sund-archive -->
- [Hämta Sund 0.14 för Windows x64 (ZIP)](https://github.com/lerutis/chatgpt-test/releases/download/sund-v0.14.0/Sund-0.14-Windows-x64.zip) · Osignerad testversion · [Filer och kontrollsummor](https://github.com/lerutis/chatgpt-test/releases/tag/sund-v0.14.0)
- [Hämta Sund 0.13 för Windows x64 (ZIP)](https://github.com/lerutis/chatgpt-test/releases/download/sund-v0.13.0/Sund-0.13-Windows-x64.zip) · Osignerad testversion · [Filer och kontrollsummor](https://github.com/lerutis/chatgpt-test/releases/tag/sund-v0.13.0)
- [Hämta Sund 0.12 för Windows x64 (ZIP)](https://github.com/lerutis/chatgpt-test/releases/download/sund-v0.12.0/Sund-0.12-Windows-x64.zip) · Defender-larm · avvakta med installation · [Filer och kontrollsummor](https://github.com/lerutis/chatgpt-test/releases/tag/sund-v0.12.0)
- [Hämta Sund 0.11 för Windows x64 (ZIP)](https://github.com/lerutis/chatgpt-test/releases/download/sund-v0.11.0/Sund-0.11-Windows-x64.zip) · Testversion · [Filer och kontrollsummor](https://github.com/lerutis/chatgpt-test/releases/tag/sund-v0.11.0)
- [Hämta Sund 0.10 för Windows x64 (ZIP)](https://github.com/lerutis/chatgpt-test/releases/download/sund-v0.10.0/Sund-0.10-Windows-x64.zip) · Defender-larm · avvakta med installation · [Filer och kontrollsummor](https://github.com/lerutis/chatgpt-test/releases/tag/sund-v0.10.0)
- [Hämta Sund 0.9 för Windows x64 (ZIP)](https://github.com/lerutis/chatgpt-test/releases/download/sund-v0.9.0/Sund-0.9-Windows-x64.zip) · Defender-larm · avvakta med installation · [Filer och kontrollsummor](https://github.com/lerutis/chatgpt-test/releases/tag/sund-v0.9.0)
- [Hämta Sund 0.8 för Windows x64 (ZIP)](https://github.com/lerutis/chatgpt-test/releases/download/sund-v0.8.0/Sund-0.8-Windows-x64.zip) · Testversion · [Filer och kontrollsummor](https://github.com/lerutis/chatgpt-test/releases/tag/sund-v0.8.0)
- [Hämta Sund 0.7 för Windows x64 (ZIP)](https://github.com/lerutis/chatgpt-test/releases/download/sund-v0.7.0/Sund-0.7-Windows-x64.zip) · Testversion · [Filer och kontrollsummor](https://github.com/lerutis/chatgpt-test/releases/tag/sund-v0.7.0)
- [Hämta Sund 0.6 för Windows x64 (ZIP)](https://github.com/lerutis/chatgpt-test/releases/download/sund-v0.6.0/Sund-0.6-Windows-x64.zip) · Testversion · [Filer och kontrollsummor](https://github.com/lerutis/chatgpt-test/releases/tag/sund-v0.6.0)
- [Hämta Sund 0.5 för Windows x64 (ZIP)](https://github.com/lerutis/chatgpt-test/releases/download/sund-v0.5.0/Sund-0.5-Windows-x64.zip) · Testversion · [Filer och kontrollsummor](https://github.com/lerutis/chatgpt-test/releases/tag/sund-v0.5.0)
- [Hämta Sund 0.4 för Windows x64 (ZIP)](https://github.com/lerutis/chatgpt-test/releases/download/sund-v0.4.0/Sund-0.4-Windows-x64.zip) · Testversion · [Filer och kontrollsummor](https://github.com/lerutis/chatgpt-test/releases/tag/sund-v0.4.0)
- [Hämta Sund 0.3 för Windows x64 (ZIP)](https://github.com/lerutis/chatgpt-test/releases/download/sund-v0.3.0/Sund-0.3-Windows-x64.zip) · Testversion · [Filer och kontrollsummor](https://github.com/lerutis/chatgpt-test/releases/tag/sund-v0.3.0)
<!-- /sund-archive -->

[SHA-256 för 0.3–0.10](downloads/SHA256SUMS.txt) · [Installationsguide](LAS-MIG.txt) · [Versionshistorik](CHANGELOG.md)

## Nytt i 0.10

Välj **Annan mapp** vid import, manuella RSS-val, sökning eller flytt. Bläddra på servern eller ange en befintlig lokal mapp. Dina standardmappar ändras inte.

Under **Inställningar** finns två separata anslutningar. Använd Sunds parkopplingskod på en annan Windows-dator (TCP 9285). Aktivera vid behov HTTPS för Transmission-appar (TCP 9286) med separat lösenord och servercertifikat. Begränsa brandväggen till egna enheter på privat nät eller VPN. Se [guiden](LAS-MIG.txt) för rätt fält och begränsningar.

## Nytt i 0.9 · Inbyggda sajter

Öppna **Sajter** på serverns Windows-skrivbord, logga in på en sajt och välj **Kontrollera och aktivera**. Sund använder separata WebView2-profiler. De aktiverade sajterna används i Sök och Discord utan krav på Prowlarr. Se [guiden och begränsningarna](DISCORD.md) för tjänsteläge. Inloggning och sökning med riktiga konton behöver verifieras.

## 0.8 · Sök på sajterna via Prowlarr

Välj **Sök** och följ [installationsguiden](DISCORD.md). Sund söker parallellt i valda torrentkällor och RSS, lokalt eller på distans. Filtrera på typ, upplösning, storlek och Freeleech. Kontrollera källa, mål och eventuell Plex-träff före hämtning.

## 0.7 · Friare Discord-sökning

Sök i aktiva RSS-flöden och sparade poster med delar av titlar, stavfel och blandad ordföljd. Boten visar film och TV med upp till fyra förslag. Kontrollera typ och mål innan du bekräftar. Se [Discord-guiden](DISCORD.md).

## 0.6 · Snabbare överföringar

Start, paus och flytt ger direkt återkoppling. Sund frågar Transmission om aktuell status direkt efter kommandot. Vid flytt står målet efter pilen tills Transmission rapporterar den nya mappen. Utfällda fillistor fortsätter uppdateras. Uppdatera båda datorerna vid fjärrstyrning.

## Öppna filer och välj rätt servermapp

Dra en eller flera .torrent-filer till Sund. Du kan också högerklicka i Utforskaren och välja **Öppna med → Sund.exe**. Kör den valfria filen **Oppna-med-Sund.cmd** för att registrera programmet som ett alternativ. Standardappen lämnas oförändrad.

Under **Inställningar → Servermappar** väljer du en gemensam mapp eller separata mappar för film och TV. Uppdatera både klienten och servern. För att rätta tidigare mål, pausa överföringarna, markera dem och välj **Flytta**. Granska varje sökväg innan du bekräftar. Vänta tills flytten är klar och verifiera filerna innan du startar igen.

## Discord

Använd `!film Titel`, `!tv Titel` eller `!sök Titel` i en privat kanal. Vanlig text ignoreras. Välj en träff och bekräfta. Bara personen som sökte får beställa. [Anslut boten och prova sökningen](DISCORD.md).

## Kom igång

1. Hämta Windows-paketet via länken ovan och packa upp det. Det innehåller en osignerad testversion.
2. Kontrollera att mappen engine finns bredvid Sund.exe.
3. Kör Sund.exe. Öppna Inställningar och välj servermappar för film och TV.
4. Lägg till ett RSS-flöde och prova manuella val innan du aktiverar regler. Första hämtningen används som baslinje.
5. För fjärrstyrning aktiverar du funktionen på servern. Öppna samma program på den andra datorn och välj Byt session.

Använd ett privat nät eller VPN. Skydda parkopplingskoden som ett administratörslösenord. Läs [guiden](LAS-MIG.txt) innan du installerar den valfria Windows-tjänsten. 7-Zip installeras separat för RAR och 7z.

## Bygg från källkod

Använd Go 1.26.5. Från projektmappen på Windows kan du köra

```powershell
Set-Location src
go test ./...
go build -trimpath -ldflags="-s -w" -o ../Sund.exe .
```

På Linux kör byggskriptet testerna och korskompilerar Windows-programmet.

```bash
bash build.sh
```

Kontrollera hämtningen mot [SHA256SUMS.txt](downloads/SHA256SUMS.txt).

## Teststatus

Testat med simulerade Transmission- och Plex-API:er samt riktiga ZIP- och 7z-arkiv på Linux. Windows-tjänsten, RAR och anslutningar till riktiga Windows-servrar behöver verifieras. Använd bara material du har rätt att dela.
