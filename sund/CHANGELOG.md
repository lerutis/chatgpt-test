# Versionshistorik

## 0.15.0 · Tio sökförslag

- Sund och Discord visar upp till tio träffar. Matchande 2160p, 4K och UHD prioriteras före övriga upplösningar. Den vanliga ordningen behålls inom grupperna.
- Alla Discord-val finns i samma meddelande. I Sund kan du filtrera och välja en annan sortering innan de tio förslagen visas.

## 0.14.0 · Sund Connect och RSS-arkiv

- Valfritt tillägg i mappen connect. Använd inloggningen i Chrome eller Edge för att söka på Superbits, TorrentLeech och TorrentDay. [Installation och felsökning](DISCORD.md#sund-connect).
- Sök och Discord använder samma källor. Direktfrågor kan utelämna kvalitetsord för bredare träffar. Vid lika poäng prioriteras Freeleech och fler seeders.
- Upp till 20 000 RSS-poster per flöde. Sökningen visar arkivets storlek och eventuella lagringsfel.

## 0.13.0 · Osignerad testversion · torrentimport

- Motorn använder loggnivå error för att undvika att Transmission 4.1.5 formaterar binära v2-data som UTF-8 i varningsloggen. Motorvarningar och informationsrader utelämnas. Fel och Sunds egen aktivitetslogg finns kvar.
- Import av torrentfiler kontrollerar metadatans struktur. Hybridfiler lämnas oförändrade. Filer med enbart v2 får ett separat felmeddelande i Sund. Magnetlänkar och URL:er hämtade direkt av motorn omfattas inte av filkontrollen.
- [Hämta 0.13 för Windows x64](https://github.com/lerutis/chatgpt-test/releases/download/sund-v0.13.0/Sund-0.13-Windows-x64.zip).

## 0.12.0 · Testversion

- Aktivera HTTP för alla Transmission-appar i samma privata IPv4-subnät. Inget godkännande av enskilda IP-adresser.
- Använd port 9287. Även aktiva portar 9285 och 9286 kan ta emot HTTP för LAN-kön. Sunds administrationsanrop kräver fortfarande TLS på nätet.
- Vid uppgradering från 0.11 är LAN avstängt tills du väljer Aktivera LAN.

## 0.11.0 · Testversion

- Sund startar en medföljande Transmission 4.1.5 med separat datamapp, kö och lokal RPC. Extern Transmission lämnas orörd.
- LAN-läge för en vald IPv4-adress utan lösenord eller certifikat. HTTPS finns kvar som alternativ.
- Windows-test för en pausad torrent och omstart av motorn.

## 0.10.0 · Testversion

- Annan mapp per hämtning och flytt, med serverbläddring även i fjärrsession.
- Separat valfri HTTPS-anslutning för Transmission-appar, med eget lösenord och certifikat. Tydligare hjälp för parkoppling i Sund.
- Inloggningsfönstret visar WebView2 uttryckligen vid öppning och återställning. Windows-testet kontrollerar att ett testformulär blir synligt efter återöppning.

## 0.9.0 · Testversion

- Sajter med separata WebView2-inloggningar för Superbits, TorrentLeech och TorrentDay.
- Valda sajter i Sök och Discord. Prowlarr är valfritt.
- Lokalt inloggningsfönster på servern, även för användare som kör Sund som tjänst.

## 0.8.0 · Testversion

- Ny sökflik med valbara RSS- och Prowlarr-källor, filter, sortering och målkontroll.
- Prowlarr på serverns lokala port 9696. Inloggningsuppgifter för sajterna hanteras i Prowlarr.
- Discord kräver !film, !tv, !sök eller !sok och visar fyra förslag per sida.

## 0.7.0 · Testversion

- Discord och provsökning söker både i aktuella RSS-listor och historik från aktiva flöden.
- Sökning med delord, stavfel, alternativa stavningar och fri ordföljd.
- TV-träffar går till TV-mappen efter bekräftelse. Separata besked vid tomma eller felande flöden.

## 0.6.0 · Testversion

- Separat hämtning av aktuell status direkt efter kommandon. Tätare kontroller medan svar väntas.
- Flytt visar begärt mål och bekräftar sökvägen först när Transmission rapporterat den.
- Beständiga rader, markeringar och utfällda filuppgifter under uppdatering.
- Återanvändning av TLS-anslutningar vid fjärrstyrning. Bakgrundshämtning av filuppgifter släpper låset för kommandon.

## 0.5.0 · Testversion

- Dra och släpp, Windows Öppna med och överlämning till redan startad klient.
- Ny gemensam servermapp, synligt mål före start och spärr mot tjänsteprofilen.
- Flytt av pausade överföringar med kontroll av målkonflikter.

## 0.4.0 · Testversion

- Discord-bot för filmbeställningar i en vald textkanal med personliga val och bekräftelse.
- Lokalt sökindex över alla aktiva RSS-flöden, upp till 2 000 kandidater per flöde.
- Provsökning, anslutningsstatus och botinställningar i lokal session och fjärrsession.
- Dubblettkontroll och skydd mot upprepade klick.

## 0.3.0 · Testversion

- Flera serieregler per RSS-flöde med filter för upplösning, HEVC, HDR och Dolby Vision.
- Skrivskyddad Plex-synk, förslag på högre upplösning och aktivitetslogg.
- Diskkontroll, schemalagda hastighetsgränser och begränsning vid uppspelning.
- Sparade serverprofiler, Windows DPAPI och valfri Windows-tjänst.

## 0.2.0

- Uppackning bredvid arkiv, godkännande av osäkra träffar och dubblettvarningar.

## 0.1.0

- Lokal och fjärrstyrd Transmission-session, RSS, servermappar och arkivhantering.
