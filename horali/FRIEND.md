# Horali: show "Playing with Horali" on your Discord profile

You need the Discord desktop app on Windows.

1. Download `Horali.exe` and double-click it.
   Windows can show "Windows protected your PC". Click **More info**, then click **Run anyway**.
2. A box says "Horali is ready". Click **OK**. Horali now runs in the background and starts by itself with Windows.
3. In Discord, open **User Settings > Activity Privacy** and turn on **Share my activity**.
4. In the Horaya server, type `/horali power:on`. The card shows in about 15 seconds.

## More commands

- `/horali power:off` hides the card.
- `/horali status:<text>` changes the line under Horali's name. `/horali reset_status:True` puts it back.
- `/horali` with no options shows if the card is on or off.

## Remove Horali

Press **Win + R**, paste this line, and press **Enter**:

```
%LOCALAPPDATA%\Horali\Horali.exe --uninstall
```
