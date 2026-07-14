' wscript.exe hosts this — guaranteed no console
Set shell = CreateObject("WScript.Shell")
shell.Run "build\luma-tray.exe tray", 0, False
