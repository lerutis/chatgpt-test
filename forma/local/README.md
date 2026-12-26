# Forma – lokal testbutik för tomma presentaskar

Installera Node.js 24 LTS. Inga paket behöver hämtas. I Windows packar du upp hela zip-filen och dubbelklickar på Starta.cmd. På andra system kör du `node server.mjs` i katalogen Form.

Öppna http://127.0.0.1:3080 i en webbläsare på samma dator. Välj Administration längst ned. Serverfönstret visar ett nytt tillfälligt lösenord vid varje start. Inloggningen gäller en timme. Stoppa servern med Ctrl+C.

## Prova butiken

1. Byt exempelpriser i hela kronor, korta beskrivningar och illustrationer via Askar. Mått och vikt är inte angivna. Lägg dem i beskrivningen när de är uppmätta. JPG, PNG och WebP upp till 12 MB komprimeras i webbläsaren.
2. Under Plånbok kan du ange en offentlig testadress för USDC på Base. Bara formatet kontrolleras. Testa med en fiktiv adress. Ange aldrig en privat nyckel eller återställningsord.
3. Öppna butiken och gör ett testköp. De senaste 100 simuleringarna visas under Testköp. Testadressen vid köptillfället sparas med simuleringen.
4. Inställningar och testköp sparas i form.sqlite. Säkerhetskopiera filen när servern är stoppad. Varukorgen sparas i webbläsaren.

## Avgränsning

Servern är endast avsedd för lokal testning. Ingen extern betalningsleverantör är ansluten. Det finns ingen skarp betalningsfunktion, ingen kortinsamling, ingen valutaväxling, inga leveransuppgifter och inget utskick. En simulering är aldrig ett betalningsbevis. Ingen produktionsdrift eller publicering ingår. Alla bilder och priser är exempel.
