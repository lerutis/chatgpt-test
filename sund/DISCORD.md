# Film och TV i Discord

Sund använder en vanlig textkanal för beställningar. Alla som kan skriva i den kan beställa film och TV. Alla som kan läsa kan se förslag, titlar och eventuella träffar i Plex. Välj en privat kanal, exempelvis **#filmönskemål**, och ge bara betrodda personer åtkomst.

## Sund Connect

1. Packa upp **hela ZIP-filen** på Windows-servern. Låt mappen `connect` ligga kvar. Ett alternativ är att kopiera den till en permanent mapp före installationen.
2. Öppna `chrome://extensions` i Chrome eller `edge://extensions` i Edge på **samma dator som Sund-servern**. Aktivera **Developer mode** och välj **Load unpacked**. Välj mappen `connect` som innehåller manifest.json.
3. Öppna Sund Connect i tilläggsmenyn. Kryssa i dina sajter och bevilja åtkomst till varje vald domän. Logga in på sajterna i samma webbläsarprofil. Använd bara källor som tillåter automatiserad sökning.
4. Välj **Sajter → Hämta parkod** i Sund på servern. Kopiera koden till tillägget och välj **Koppla** inom tre minuter. Håll koden privat. Den används för den lokala anslutningen och ska aldrig delas i chatt. Bara en webbläsarprofil kan vara ansluten åt gången.
5. Kontrollera att det står **Sund Connect** vid varje önskad sajt i Sund. Klicka på **Kontrollera och aktivera**. Testa en äldre titel under **Sök** med RSS avmarkerat och läs antalet träffar per sajt. Discord använder samma aktiva källor.
6. Låt webbläsaren vara igång. Sajternas flikar kan stängas. Vid avbrott försöker tillägget ansluta igen inom ungefär en minut. Redan inloggade WebView2-profiler kan användas när Connect saknas. Inaktivera en sajt i Sund för att stoppa dess direktsökningar helt.

Vid uppgradering, välj **Reload** om du ersätter mappen på samma plats. Om mappen flyttats kan du behöva läsa in tillägget och koppla igen. För att avsluta, välj **Koppla från** i Sund och tillägget och ta bort tillägget. Vid en utgången sajtsession, logga in igen i rätt profil.

### Vad som delas

Tillägget använder webbläsarens vanliga inloggning på de valda sajterna. Det har ingen behörighet att läsa kakor och skickar inga lösenord till Sund. Sund lämnar ut sökfrågor till valda sajter och tar emot träffar och vald torrentfil. Bara anslutningen till 127.0.0.1 på port 9284 används för kontakten med Sund. Du behöver inte öppna någon ny nätverksport. Tillägget lagrar parkopplingsnyckeln i den lokala webbläsarprofilen. Skydda profilen och lämna aldrig ut privata RSS-länkar eller torrentfiler.

Sökningen frågar sajtens katalog och tar emot upp till 100 träffar per källa. Kvalitetsord som 4K påverkar sorteringen lokalt. Vid få träffar, prova en kortare del av titeln. Sajtens sökformat, inloggningskrav och begränsningar kan ändras. Den här testversionen är testad med simulerade svar, inte med privata konton.

### Lokalt RSS-arkiv

Upp till 20 000 unika poster per flöde sparas på servern. De första 2 000 finns i Sunds vanliga inställningsfil och resten i separata Windows-skyddade arkiv. Tidigare index följer med vid uppgradering. Det går inte att återskapa äldre poster som Sund aldrig sett eller redan har rensat. Pausade flöden och flöden med hämtningsfel ingår inte i sökningen. Vid borttagning av ett flöde eller byte av URL raderas dess arkiv. Arkivet kräver ingen öppen webbläsare.

## Så fungerar det

1. Skriv ett nytt meddelande med ett kommando. **!film Fjorden** söker film och osäkra träffar, **!tv Fjorden S01** söker TV och **!sök Fjorden** eller **!sok Fjorden** söker båda. Boten ignorerar vanlig text.
2. Sund visar upp till tio förslag i ett meddelande. Matchande 2160p, 4K och UHD prioriteras. Utan sådana träffar gäller den vanliga sorteringen. Välj ett nummer för att se titeln och målet. Välj **Avbryt** för att avstå.
3. Klicka på **Bekräfta hämtning**. Bara den som sökte får bekräfta, inom fem minuter. Valet kan användas en gång. Vid omstart eller ny anslutning kan du behöva söka igen.
4. Boten uppdaterar svaret när Transmission tagit emot beställningen. Det betyder att filmen ligger i kön. Uppackning och Plex-kontroll följer serverns inställningar.

Sund tillåter en sökning per person var femte sekund. Direktmeddelanden, trådar, svar på andra meddelanden, länkar, andra botar och webhooks ignoreras. Bara kommandon med ett sökord skickas till sökfunktionen.

## Inbyggda sajter i Sund 0.9 · testversion

1. Öppna Sund.exe på serverns Windows-skrivbord. Välj **Sajter → Öppna sajt** vid Superbits, TorrentLeech eller TorrentDay. Kontrollera domänen i fönstret. Använd bara källor som tillåter automatiserad sökning och material du har rätt att hämta.
2. Logga in direkt hos sajten och slutför eventuell tvåfaktorsinloggning. Stäng fönstret med X efter inloggningen. Fönstret döljs och sessionen finns kvar. Sunds separata WebView2-profiler ligger i %LOCALAPPDATA%\Sund\Sites. Sund läser inga lösenord eller cookies ur din vanliga webbläsare.
3. Välj **Kontrollera och aktivera**. Sund testar en sökning efter ordet film. Ett läsbart svar från sökfunktionen ger status Ansluten. Sök sedan efter en titel under **Sök**. Aktiverade källor används även för Discord. För att undvika dubbla frågor kan du koppla bort en tidigare Prowlarr-konfiguration via Sök → Prowlarr.
4. Via fjärrstyrning kan du kontrollera, aktivera, avaktivera och söka. Själva inloggningen kräver åtkomst till serverns Windows-skrivbord. Kör du Sund som tjänst behöver du starta Sund.exe i din egen Windows-session på servern efter omstart. Om du loggar ut från Windows försvinner den interaktiva delen. RSS och tjänsten kan fortsätta köras.
5. Inaktivera en sajt för att stoppa nya sökningar. För att avsluta sessionen, välj Öppna sajt och logga ut via sajtens egen meny. Profilen sparas. Om du vill rensa den helt kan du avsluta Sund inklusive eventuell tjänst och ta bort just den sajtens profilmapp.

Inbyggda sajter kräver Microsoft Edge WebView2 Runtime. Inga extra serverportar används. Vid fel efter byte av version, starta om Sund på servern. Testa först en sajt. Källornas egna svar, sökregler och begränsningar gäller. Sajterna kan ändra sina gränssnitt, kräva ny inloggning eller hindra inbyggda webbläsare. Vid sådana problem fungerar RSS separat. Statusen uppdateras vid kontroll och sökning. Vänta fem sekunder mellan sökningar hos TorrentLeech.

Stödet bygger på publikt beskrivna sökformat för [Superbits](https://github.com/Prowlarr/Indexers/blob/master/definitions/v11/superbits.yml), [TorrentLeech](https://github.com/Prowlarr/Indexers/blob/master/definitions/v11/torrentleech.yml) och [TorrentDay](https://github.com/Prowlarr/Prowlarr/blob/develop/src/NzbDrone.Core/Indexers/Definitions/TorrentDay.cs). Testat med simulerade söksvar. Privata konton har inte testats.

## Valfritt alternativ · Prowlarr

1. Installera [Prowlarr för Windows](https://wiki.servarr.com/prowlarr/installation/windows) på samma dator som Sund-servern. Välj Windows Service för drift utan inloggad användare. Använd port 9696, tom URL Base och lokal HTTP. Skydda Prowlarr med inloggning och begränsa åtkomst till servern.
2. Öppna [Prowlarr på servern](http://127.0.0.1:9696). Under **Indexers → Add Indexer** väljer du en sajt i taget. Använd bara källor som tillåter användningen och material som du har rätt att hämta.
3. **Superbits** och **TorrentDay** använder fältet **Cookie**. Logga in i webbläsaren på rätt sajt och följ **How to get the Cookie** i Prowlarr. En utgången session kräver ny inloggning och uppdaterad cookie. **TorrentLeech** använder **Username**, **Password** och vid tvåfaktorsinloggning även **Alt 2FA Token** från webbplatsens profil. Följ fälten i din installerade version. Dela aldrig kakor, tokens eller personliga länkar i chatt.
4. Lämna **Redirect** avstängt. Välj **Test → Save** på varje sajt och prova en sökning i Prowlarr. Sund hämtar torrentfilen via Prowlarr. Sund följer inga omdirigeringar och stöder här källor som returnerar en torrentfil. Ingen separat nedladdningsklient behöver konfigureras i Prowlarr.
5. Kopiera **Settings → General → Security → API Key** direkt till **Sund → Sök → Prowlarr**. Välj **Testa anslutning**, markera 1–8 aktiva källor och välj **Spara valda källor**. Testet kontrollerar åtkomst till Prowlarr och visar vilka källor som är aktiverade eller tillfälligt spärrade. Kontrollera sajtens inloggning med **Test** i Prowlarr.
6. Alla sparade källor används även för Discord. Kryssrutorna vid sökfältet gäller bara den aktuella sökningen i Sund. Sökningarna skickas till valda sajter via Prowlarr. Du kan koppla från och glömma nyckeln i Sund. RSS fortsätter fungera separat.

Sund frågar efter upp till 100 träffar per källa i film- och TV-kategorier och visar upp till tio förslag efter filtrering av upp till 400 träffar i klienten. Resultaten beror på sajtens sökfunktion. Vid noll träffar, prova originaltitel eller färre ord. Metadata som storlek, datum, seeders och Freeleech visas när de är tillgängliga. Storleksfilter utesluter poster utan känd storlek. Vid tidsgräns för en källa kan övriga ge träffar. Bekräfta i Sund inom sex minuter, på Discord inom fem.

## Anslut dina RSS-flöden

Öppna **RSS-flöden → Nytt flöde** på rätt Sund-server. Lägg till ett flöde i taget för TorrentLeech, TorrentDay, Superbits eller andra källor som du har rätt att använda. Kopiera din personliga HTTPS-adress från respektive sajts RSS-inställningar direkt till Sund. Dela aldrig en sådan länk i Discord eller på GitHub.

- Alla aktiva flöden som hämtats utan fel ingår. Pausa ett flöde för att ta bort det ur sökningen. Ta bort flödet för att rensa dess lokala sökindex.
- Vill du att alla hämtningar ska kräva godkännande? Lämna automatisk hämtning avstängd. Befintliga RSS-regler fungerar oberoende av Discord och kan själva starta nedladdningar.
- RSS eller Atom behöver innehålla en direktlänk till en torrentfil eller magnet. En länk som leder till en inloggningssida eller presentationssida räcker inte. Sund läser inga cookies från webbläsaren.
- Varje kontroll läser högst 250 poster. Sund sparar upp till 20 000 poster i sökhistoriken per flöde lokalt. Arkivet byggs från första hämtningen i 0.4. RSS-sökningen omfattar bara poster som Sund har sett. Länkar kan upphöra att fungera.
- Sund söker i synliga RSS-rader och sparad historik. TV-träffar går till TV-mappen, filmer och bekräftade osäkra träffar till filmmappen. Kontrollera typ och titel före bekräftelse. Välj mappar under **Inställningar → Servermappar**. Om den är tom används den gemensamma mappen. Om båda är tomma stoppas beställningen.
- Testa via **Discord → Prova botens sökning** innan du ansluter boten. Provsökningen skriver inget i kanalen.

## Skapa boten en gång

1. Gå till [Discord Developer Portal](https://discord.com/developers/applications), skapa en applikation och öppna **Bot**. Slå på **Message Content Intent** under **Privileged Gateway Intents** och spara. Boten behöver ingen publik serveradress och inget fält för Interactions Endpoint URL.
2. Under **Installation** väljer du **Guild Install** med behörighetsomfånget **bot**. Ge boten **View Channels**, **Send Messages** och **Read Message History**. Installera via appens installationslänk på din server. Administratörsbehörighet behövs inte för boten. Begränsa dess kanalåtkomst i Discord.
3. Aktivera **Utvecklarläge** under **Användarinställningar → Avancerat** i Discord. Högerklicka eller håll inne på filmkanalen och välj **Kopiera kanal-ID**.
4. Öppna fliken **Discord** i Sund på servern eller i parkopplad fjärrsession. Fyll i kanal-ID. Hämta en bot-token under **Bot** i utvecklarportalen och klistra in den direkt i Sund. Använd en egen bot för Sund. En återställning av en befintlig token gör den gamla ogiltig.
5. Kryssa i **Lyssna i den här kanalen** och välj **Spara och anslut**. Vänta på **Ansluten**. Kör bara en Sund-instans med samma bot. Kontrollera att Sund och Transmission är igång.
6. Om du vill stoppa boten, avmarkera lyssning och spara eller välj **Koppla från och glöm token**. Om någon obehörig fått tillgång till nyckeln måste du också återställa den hos Discord.

Bot-token lagras i Sunds DPAPI-skyddade inställningar på Windows. Anslutningen till Discord är utgående. Öppna ingen ny port. Botens svar innehåller inga nedladdningslänkar eller disksökvägar. Filmnamn och beställningar hamnar i kanalen och bekräftade titlar i Sunds aktivitetslogg.

## Om något saknas

**Inga träffar** – Kontrollera den senaste RSS-hämtningen och prova originaltitel eller färre ord. Prova delar av ord, valfri ordföljd eller en kortare sökfras. Mindre stavfel tolereras. 4K, UHD och 2160p hanteras som samma sökord. Utelämna årtal och avsnitt om du är osäker. Sorteringen prioriterar matchande titel, tydliga filmnamn och upplösning.

**Dubblett** – Om Sund redan känner till filmen stoppas en ny beställning. En identifierad uppgradering till högre upplösning kan godkännas. Den tidigare filen behålls. Vid osäker träff kan du granska manuellt i Sund. Om Plex-synken är aktiverad behöver den fungera innan en beställning kan genomföras.

**Boten svarar inte** – Kontrollera att du valde ett vanligt textkanal-ID, att du skriver ett nytt meddelande, att boten kan se och svara i kanalen samt att Message Content Intent är på. Se flikarna Discord och Aktivitetslogg i Sund. Kontrollera även att boten inte är ansluten till en annan applikation eller en annan Sund-server.
