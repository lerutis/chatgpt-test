# Vila

Svensk poddspelare för Android 8 eller senare. Första testversionen använder Jetpack Compose, Media3 och ExoPlayer.

## Kom igång

Öppna [Vila Android i Actions](https://github.com/lerutis/chatgpt-test/actions/workflows/vila.yml), välj en godkänd körning och hämta artefakten **Vila** när du är inloggad på GitHub. Packa upp zip-filen och öppna APK-filen på telefonen. Testbygget är debug-signerat. Om byggcachen rensas kan nyckeln ändras. Då kan en ominstallation krävas och lokala data försvinna.

- Exportera en OPML-fil från AntennaPod. Välj **Bibliotek → Importera OPML**. Bara prenumerationerna följer med. Befintliga poddar behålls.
- Sök efter namn via Apple Podcasts eller ange en direkt HTTPS-adress. Öppna podden och tryck på **Följ podden**. Upp till 150 avsnitt visas per flöde.
- Tryck på ett avsnitt för att starta en ny kö. Använd plusknappen för att lägga till fler. Kön finns kvar i den aktiva spelaren. Senaste avsnitt och lyssningspositioner lagras lokalt.
- Hastighetsknappen växlar mellan 0,75× och 2×. Med sovtimern väljer du 1–120 minuter eller avsnittsslut. Tidsläget räknar även pauser medan tjänsten lever. Nedtoningen sänker enbart spelarens volym under de sista 20 sekunderna. Ingen timer återstartas efter att processen avslutats.

## Energi och integritet

Inga schemalagda flödeshämtningar, sensorer, analysverktyg eller återkommande systemlarm. Uppspelningen använder Media3:s lokala väckningslås. Positionen sparas varje minut under uppspelning och vid paus. En pausad ström stoppas efter en minut. Android kan behålla processen i minnet. Tidsläget använder elapsedRealtime och en schemalagd återkontroll vid nedtoning eller stopp. Under uppspelning med släckt skärm behöver appen inga sekundvisa gränssnittsuppdateringar.

Sökord skickas till Apple. Flöden, omslag och ljud hämtas från respektive leverantör. Länkar kan innehålla privata uppgifter och sparas lokalt. Endast HTTPS. Ingen offlinehämtning eller molnsynk i den här versionen.

## Verifiera på telefon

1. Spela ett långt avsnitt, ställ in två minuter och lås skärmen. Kontrollera nedtoning efter 100 sekunder, stopp efter 120 och normal volym vid nästa start. Testa även med Bluetooth och 1,5×.
2. Lägg två avsnitt i kön och välj avsnittsslut. Spola 30 sekunder framåt när 10 sekunder återstår. Nästa avsnitt ska vara tyst. Upprepa utan spolning.
3. Byt tid, avbryt under nedtoning och kontrollera att ljudet återställs. Pausa och återuppta inom en minut. Rotera telefonen och kontrollera återstående tid.
4. Jämför samma avsnitt, nätanslutning, Bluetooth-enhet och skärmtid i båda apparna. Mät en timmes uppspelning och därefter två timmars vila separat. Spara före- och eftervärden med `adb shell dumpsys batterystats se.lerutis.vila`. Granska CPU-tid, partiella väckningslås och nätverkstrafik. Kontrollera tjänstens status med `adb shell dumpsys activity services se.lerutis.vila`. Ingen batterivinst är uppmätt ännu.

Bakgrund för testfallen finns i AntennaPod [#8185](https://github.com/AntennaPod/AntennaPod/issues/8185), [#8591](https://github.com/AntennaPod/AntennaPod/issues/8591) och [ClockSleepTimer](https://github.com/AntennaPod/AntennaPod/blob/develop/playback/service/src/main/java/de/danoeh/antennapod/playback/service/internal/ClockSleepTimer.java). Rapporterna fastställer ingen gemensam orsak.

## Bygg

Kör `gradle testDebugUnitTest assembleDebug` i katalogen vila med JDK 17, Gradle 8.11.1 och Android SDK 35. APK-filen skapas i build/outputs/apk/debug. Enhetstesterna testar timerberäkningen. Ljud, låsskärm och energiförbrukning behöver testas separat.
