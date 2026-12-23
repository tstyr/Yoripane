[Setup]
AppId=Yoripane.Windows
AppName=Yoripane
AppVersion=0.2.0-preview.1
AppPublisher=Yoripane
DefaultDirName={autopf}\Yoripane
DisableDirPage=yes
DisableProgramGroupPage=yes
UsePreviousAppDir=no
UninstallDisplayIcon={app}\Yoripane.exe
OutputDir=..\scratch
OutputBaseFilename=Yoripane-0.2.0-preview.1-Setup-x64
PrivilegesRequired=admin
ArchitecturesAllowed=x64
ArchitecturesInstallIn64BitMode=x64
MinVersion=10.0.22000
WizardStyle=modern
Compression=lzma2
ArchiveExtraction=full
AppMutex=Local\YoripaneResident
SetupMutex=YoripaneSetup
CloseApplications=no
RestartApplications=no

[Languages]
Name: "japanese"; MessagesFile: "compiler:Languages\Japanese.isl"

[Tasks]
Name: desktopicon; Description: "デスクトップにショートカットを作成"
Name: publicnet; Description: "Windows が「パブリック」と判定した信頼できる自宅 LAN でも許可する"; Flags: unchecked

[Files]
Source: "..\scratch\YoripaneInstalled.exe"; DestName: "Yoripane.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\scratch\THIRD-PARTY.txt"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\LICENSE"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\README.ja.md"; DestDir: "{app}"; Flags: ignoreversion
Source: "https://github.com/GyanD/codexffmpeg/releases/download/9.1/ffmpeg-9.1-essentials_build.zip"; DestName: "ffmpeg.zip"; DestDir: "{app}\tools"; Hash: "b9bbbb3acece000cbeec994f856649354e52c773807841e78908374b24d658fd"; ExternalSize: 119467219; Flags: external download extractarchive recursesubdirs ignoreversion
Source: "https://github.com/VirtualDrivers/Virtual-Display-Driver/releases/download/26.12.3/VirtualDisplayDriver-x64.Driver.Only.zip"; DestName: "vdd.zip"; DestDir: "{tmp}\driver"; Hash: "9238068c6288e05445381e7bfb111d71e1a554d44f5f9293d5156d181c83c066"; ExternalSize: 189381; Flags: external download extractarchive recursesubdirs ignoreversion; Check: NeedDriver
Source: "https://github.com/nefarius/nefcon/releases/download/v1.21.1/nefcon_v1.21.1.zip"; DestName: "nefcon.zip"; DestDir: "{tmp}\nef"; Hash: "28292f4b1417484db6ad23c47ffc18ea99d3de3bdb3bbbe60c8ed11703a3780a"; ExternalSize: 2752287; Flags: external download extractarchive recursesubdirs ignoreversion; Check: NeedDriver

[Icons]
Name: "{commonprograms}\Yoripane"; Filename: "{app}\Yoripane.exe"; WorkingDir: "{app}"
Name: "{commondesktop}\Yoripane"; Filename: "{app}\Yoripane.exe"; WorkingDir: "{app}"; Tasks: desktopicon

[Run]
Filename: "{app}\Yoripane.exe"; Description: "Yoripane を開いて QR コードを表示する"; Flags: postinstall nowait skipifsilent runasoriginaluser

[UninstallDelete]
Type: files; Name: "{app}\receiver.txt"

[Code]
const
  RuleName = 'Yoripane.Setup.WebRTC.UDP';
  RootDevices = 'SYSTEM\CurrentControlSet\Enum\ROOT\DISPLAY';
var
  Site: TInputQueryWizardPage;
  InstallDriver, RebootPending: Boolean;

function HasDriver: Boolean;
var
  Keys: TArrayOfString;
  Id: String;
  I: Integer;
begin
  Result := False;
  if RegGetSubkeyNames(HKLM64, RootDevices, Keys) then
    for I := 0 to GetArrayLength(Keys)-1 do
      if RegQueryMultiStringValue(HKLM64, RootDevices + '\' + Keys[I], 'HardwareID', Id) then
        if Pos('ROOT\MTTVDD', Uppercase(Id)) > 0 then begin
          Result := True;
          Exit;
        end;
end;

function NeedDriver: Boolean;
begin
  Result := InstallDriver;
end;

function ValidSite(S: String): Boolean;
var
  I: Integer;
begin
  Result := False;
  if (Length(S)<12) or (Length(S)>200) or (Copy(S,1,8)<>'https://') then Exit;
  Delete(S,1,8);
  if (Pos('.',S)<2) or (Pos('..',S)>0) or (Pos('.-',S)>0) or (Pos('-.',S)>0) or (S[1]='-') then Exit;
  for I := 1 to Length(S) do
    if Pos(S[I],'abcdefghijklmnopqrstuvwxyz0123456789.-')=0 then Exit;
  Result := Pos(S[Length(S)],'abcdefghijklmnopqrstuvwxyz')>0;
end;

procedure InitializeWizard;
var
  Old: AnsiString;
begin
  InstallDriver := not HasDriver;
  Site := CreateInputQueryPage(wpWelcome, 'iPad とつなぐ準備', '受信サイトを一度だけ登録します',
    '配布元から別途案内された信頼できる Yoripane の受信サイトを入力してください。PC や iPad の IP アドレスは不要です。'+#13#10+#13#10+
    'FFmpeg 9.1 をダウンロードします。仮想ディスプレイが未導入なら、Virtual Display Driver と導入ツール NefCon も取得します。画面が一時的に切り替わる場合があります。'+#13#10+#13#10+
    '同一 LAN の映像通信用に、このアプリの UDP 48200～48209 を許可します。');
  Site.Add('受信サイトの URL（https:// から始まるアドレス）', False);
  if LoadStringFromFile(ExpandConstant('{autopf}\Yoripane\receiver.txt'),Old) then Site.Values[0]:=Trim(String(Old));
end;

function NextButtonClick(Page: Integer): Boolean;
var
  S: String;
begin
  Result := True;
  if Page <> Site.ID then Exit;
  S := Lowercase(Trim(Site.Values[0]));
  if (Length(S)>0) and (S[Length(S)]='/') then Delete(S,Length(S),1);
  Result := ValidSite(S);
  if not Result then MsgBox('受信サイトの https:// とドメインだけを入力してください。IP アドレスや QR の接続キーは使いません。',mbError,MB_OK)
  else Site.Values[0] := S;
end;

function PrepareToInstall(var NeedsRestart: Boolean): String;
begin
  Result := '';
  if not ValidSite(Site.Values[0]) then Result := '受信サイトを入力してください。';
end;

procedure ConfigureRule(RemoveOnly: Boolean);
var
  Policy, Rule: Variant;
begin
  Policy := CreateOleObject('HNetCfg.FwPolicy2');
  Policy.Rules.Remove(RuleName);
  if RemoveOnly then Exit;
  Rule := CreateOleObject('HNetCfg.FWRule');
  Rule.Name := RuleName;
  Rule.ApplicationName := ExpandConstant('{app}\Yoripane.exe');
  Rule.Direction := 1;
  Rule.Protocol := 17;
  Rule.LocalPorts := '48200-48209';
  Rule.RemoteAddresses := 'LocalSubnet';
  Rule.InterfaceTypes := 'LAN,Wireless';
  Rule.Profiles := 2;
  if WizardIsTaskSelected('publicnet') then Rule.Profiles := 6;
  Rule.Action := 1;
  Rule.Enabled := True;
  Policy.Rules.Add(Rule);
end;

function RunStep(FileName, Args: String): Boolean;
var
  Code: Integer;
begin
  Result := Exec(FileName,Args,ExpandConstant('{tmp}'),SW_HIDE,ewWaitUntilTerminated,Code);
  if Result and (Code=3010) then RebootPending := True
  else Result := Result and (Code=0);
  Log(Format('Step %s returned %d',[ExtractFileName(FileName),Code]));
end;

procedure InstallVirtualDisplay;
var
  Tool, Inf, Settings: String;
begin
  if not InstallDriver or HasDriver then Exit;
  WizardForm.StatusLabel.Caption := '仮想ディスプレイを準備しています…';
  Tool := ExpandConstant('{tmp}\nef\x64\nefconc.exe');
  Inf := ExpandConstant('{tmp}\driver\MttVDD.inf');
  Settings := 'C:\VirtualDisplayDriver';
  if not DirExists(Settings) then begin
    if not CreateDir(Settings) or not FileCopy(ExpandConstant('{tmp}\driver\vdd_settings.xml'),Settings+'\vdd_settings.xml',True) then
      RaiseException('仮想画面の初期設定を作成できませんでした。');
  end;
  if not RunStep(Tool,'--create-device-node --hardware-id "Root\MttVDD" --class-name Display --class-guid "{4D36E968-E325-11CE-BFC1-08002BE10318}" --no-duplicates') then
    RaiseException('仮想ディスプレイの作成に失敗しました。');
  if not RunStep(Tool,'--install-driver --inf-path "'+Inf+'"') then begin
    RunStep(Tool,'--remove-device-node --hardware-id "Root\MttVDD" --class-guid "{4D36E968-E325-11CE-BFC1-08002BE10318}"');
    RaiseException('Windows がドライバーをインストールできませんでした。署名とデバイス管理ポリシーをご確認ください。');
  end;
  if RebootPending then Exit;
  if not RunStep(ExpandConstant('{app}\Yoripane.exe'),'-prepare-new-display') then
    MsgBox('Windows のディスプレイ設定で新しい仮想画面だけを「このディスプレイへの接続を切断する」にしてください。必要に応じて PC を再起動してください。',mbInformation,MB_OK);
end;

function NeedRestart: Boolean;
begin
  Result := RebootPending;
end;

procedure CurStepChanged(Step: TSetupStep);
begin
  if Step=ssPostInstall then begin
    if not SaveStringToFile(ExpandConstant('{app}\receiver.txt'),AnsiString(Site.Values[0]),False) then RaiseException('受信サイトを保存できませんでした。');
    InstallVirtualDisplay;
    ConfigureRule(False);
  end;
end;

procedure CurUninstallStepChanged(Step: TUninstallStep);
begin
  if Step=usUninstall then ConfigureRule(True);
end;
