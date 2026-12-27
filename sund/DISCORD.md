# Film och TV i Discord

Sund använder en vanlig textkanal för beställningar. Alla som kan skriva i den kan beställa film och TV. Alla som kan läsa kan se förslag, titlar och eventuella träffar i Plex. Välj en privat kanal, exempelvis **#filmönskemål**, och ge bara betrodda personer åtkomst.

## Så fungerar det

1. Skriv hela eller delar av titeln i ett nytt meddelande, exempelvis **Fjorden 2026**. Det behövs inget kommando.
2. Sund svarar med upp till fyra numrerade förslag. Välj ett nummer för att se titeln och målet. Välj **Avbryt** för att avstå.
3. Klicka på **Bekräfta hämtning**. Bara den som sökte får bekräfta, inom fem minuter. Valet kan användas en gång. Vid omstart eller ny anslutning kan du behöva söka igen.
4. Boten uppdaterar svaret när Transmission tagit emot beställningen. Det betyder att filmen ligger i kön. Uppackning och Plex-kontroll följer serverns inställningar.

Sund tillåter en sökning per person var femte sekund. Direktmeddelanden, trådar, svar på andra meddelanden, länkar, andra botar och webhooks ignoreras. Använd en separat kanal för att undvika att vanlig konversation tolkas som titlar.

## Anslut dina RSS-flöden

Öppna **RSS-flöden → Nytt flöde** på rätt Sund-server. Lägg till ett flöde i taget för TorrentLeech, TorrentDay, Superbits eller andra källor som du har rätt att använda. Kopiera din personliga HTTPS-adress från respektive sajts RSS-inställningar direkt till Sund. Dela aldrig en sådan länk i Discord eller på GitHub.

- Alla aktiva flöden som hämtats utan fel ingår. Pausa ett flöde för att ta bort det ur sökningen. Ta bort flödet för att rensa dess lokala sökindex.
- Vill du att alla hämtningar ska kräva godkännande? Lämna automatisk hämtning avstängd. Befintliga RSS-regler fungerar oberoende av Discord och kan själva starta nedladdningar.
- RSS eller Atom behöver innehålla en direktlänk till en torrentfil eller magnet. En länk som leder till en inloggningssida eller presentationssida räcker inte. Sund läser inga cookies från webbläsaren.
- Varje kontroll läser högst 250 poster. Sund sparar upp till 2 000 poster i sökhistoriken per flöde lokalt. Arkivet byggs från första hämtningen i 0.4. Sökningen omfattar bara poster som Sund har sett. Länkar kan upphöra att fungera.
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
