Unicode true

####
## Installateur d'Agend'agent (NSIS), produit par `wails build -nsis`.
##
## ENCODAGE : ce fichier doit rester en UTF-8 AVEC BOM. Sans BOM, makensis
## sous Windows le lit en Windows-1252 et les accents s'affichent « Ã© ».
##
## Installation pour l'utilisateur courant, SANS droits administrateur :
## programme dans %LOCALAPPDATA%\Programs\Agend'agent, raccourcis dans le menu
## Démarrer et sur le Bureau, désinstallation depuis les Paramètres de Windows.
##
## Les DONNÉES (base, documents, sauvegardes) ne sont jamais dans le dossier du programme : elles
## sont dans le dossier choisi au premier lancement. La désinstallation ne
## supprime que les fichiers posés par l'installateur.
##
## Le fichier « agendagent.installe » posé à côté de l'exécutable lui indique
## qu'il est installé (et non décompressé d'un ZIP, version portable).
####
!define INFO_PROJECTNAME        "agendagent"
!define PRODUCT_EXECUTABLE      "agendagent.exe"
!define UNINST_KEY_NAME         "Agendagent"
!ifndef REQUEST_EXECUTION_LEVEL
    !define REQUEST_EXECUTION_LEVEL "user"
!endif
!ifndef WAILS_INSTALL_SCOPE
    !define WAILS_INSTALL_SCOPE "user"
!endif
!define MARQUE_INSTALLATION     "agendagent.installe"

!define WAILS_WIN10_REQUIRED "Agend'agent nécessite Windows 10 ou 11."
!define WAILS_ARCHITECTURE_NOT_SUPPORTED "Agend'agent nécessite Windows 64 bits (x64)."

!include "wails_tools.nsh"

# La version doit compter quatre nombres.
VIProductVersion "${INFO_PRODUCTVERSION}.0"
VIFileVersion    "${INFO_PRODUCTVERSION}.0"

VIAddVersionKey "CompanyName"     "${INFO_COMPANYNAME}"
VIAddVersionKey "FileDescription" "Installation d'${INFO_PRODUCTNAME}"
VIAddVersionKey "ProductVersion"  "${INFO_PRODUCTVERSION}"
VIAddVersionKey "FileVersion"     "${INFO_PRODUCTVERSION}"
VIAddVersionKey "LegalCopyright"  "${INFO_COPYRIGHT}"
VIAddVersionKey "ProductName"     "${INFO_PRODUCTNAME}"

ManifestDPIAware true

!include "MUI2.nsh"
!include "LogicLib.nsh"
!include "WordFunc.nsh"

!define MUI_ICON "..\icon.ico"
!define MUI_UNICON "..\icon.ico"
!define MUI_ABORTWARNING

# Textes des pages d'accueil et de fin : première installation ou mise à
# jour, selon la version déjà installée (voir .onInit).
Var VersionInstallee
Var TitreAccueil
Var TexteAccueil
Var TitreFin
Var TexteFin

!define MUI_WELCOMEPAGE_TITLE "$TitreAccueil"
!define MUI_WELCOMEPAGE_TEXT "$TexteAccueil"
!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_INSTFILES
!define MUI_FINISHPAGE_TITLE "$TitreFin"
!define MUI_FINISHPAGE_TEXT "$TexteFin"
!define MUI_FINISHPAGE_RUN "$INSTDIR\${PRODUCT_EXECUTABLE}"
!define MUI_FINISHPAGE_RUN_TEXT "Lancer Agend'agent"
!insertmacro MUI_PAGE_FINISH

!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES

!insertmacro MUI_LANGUAGE "French"

Name "${INFO_PRODUCTNAME}"
OutFile "..\..\bin\agendagent-installation.exe"
InstallDir "$LOCALAPPDATA\Programs\Agend'agent"
ShowInstDetails nevershow
ShowUninstDetails nevershow

!define TEXTE_PRESENTATION "Agend'agent gère les horaires, les absences et les missions des agents des collectivités. Les données restent sur ce poste, chiffrées."

Function .onInit
    !insertmacro wails.checkArchitecture

    StrCpy $TitreAccueil "Installation d'Agend'agent"
    StrCpy $TexteAccueil "${TEXTE_PRESENTATION}$\r$\n$\r$\nL'installation ne demande pas de droits administrateur : Agend'agent est installé pour vous seul, sur ce poste.$\r$\n$\r$\nCliquez sur Suivant pour continuer."
    StrCpy $TitreFin "Agend'agent est installé"
    StrCpy $TexteFin "Au premier lancement, choisissez un mot de passe et notez bien le code de secours affiché.$\r$\n$\r$\nUn raccourci a été ajouté dans le menu Démarrer et sur le Bureau."

    # Version déjà installée : celle inscrite par l'installateur précédent
    # dans la liste des applications de Windows.
    SetRegView 64
    ReadRegStr $VersionInstallee HKCU "${UNINST_KEY}" "DisplayVersion"
    ${If} $VersionInstallee != ""
        # 0 : même version ; 1 : celle-ci est plus récente ; 2 : plus ancienne.
        ${VersionCompare} "${INFO_PRODUCTVERSION}" "$VersionInstallee" $0
        ${If} $0 == 2
            MessageBox MB_ICONSTOP "Agend'agent $VersionInstallee est déjà installé sur ce poste.$\r$\n$\r$\nCet installateur contient la version ${INFO_PRODUCTVERSION}, plus ancienne : l'installation est annulée.$\r$\n$\r$\nTéléchargez le dernier installateur depuis la page Releases du projet." /SD IDOK
            Abort
        ${EndIf}
        ${If} $0 == 0
            StrCpy $TitreAccueil "Réinstallation d'Agend'agent"
            StrCpy $TexteAccueil "Agend'agent ${INFO_PRODUCTVERSION} est déjà installé : il va être réinstallé à l'identique, ce qui répare un programme endommagé. Vos données sont conservées.$\r$\n$\r$\nFermez Agend'agent avant de continuer.$\r$\n$\r$\nCliquez sur Suivant pour continuer."
            StrCpy $TitreFin "Agend'agent est réinstallé"
        ${Else}
            StrCpy $TitreAccueil "Mise à jour d'Agend'agent"
            StrCpy $TexteAccueil "Agend'agent $VersionInstallee est installé sur ce poste : il va être mis à jour vers la version ${INFO_PRODUCTVERSION}. Vos données et vos réglages sont conservés.$\r$\n$\r$\nSi cette version change le format des données, Agend'agent en garde une copie avant de les adapter.$\r$\n$\r$\nFermez Agend'agent, puis cliquez sur Suivant pour continuer."
            StrCpy $TitreFin "Agend'agent est à jour"
        ${EndIf}
        StrCpy $TexteFin "Vos données sont conservées. Si leur format a changé, une copie d'avant est gardée automatiquement à l'ouverture."
    ${EndIf}
FunctionEnd

Section
    !insertmacro wails.setShellContext

    # Pas d'installation de WebView2 (téléchargement) : il est présent sur
    # Windows 10 et 11 ; s'il manque, Agend'agent l'indique au lancement.

    SetOutPath $INSTDIR
    !insertmacro wails.files

    FileOpen $0 "$INSTDIR\${MARQUE_INSTALLATION}" w
    FileWrite $0 "Agend'agent installé : les données sont dans le dossier choisi au premier lancement (voir À propos).$\r$\n"
    FileClose $0

    CreateShortcut "$SMPROGRAMS\${INFO_PRODUCTNAME}.lnk" "$INSTDIR\${PRODUCT_EXECUTABLE}"
    CreateShortCut "$DESKTOP\${INFO_PRODUCTNAME}.lnk" "$INSTDIR\${PRODUCT_EXECUTABLE}"

    !insertmacro wails.writeUninstaller
SectionEnd

Section "uninstall"
    !insertmacro wails.setShellContext

    # Seulement les fichiers posés par l'installateur : jamais les données.
    Delete "$INSTDIR\${PRODUCT_EXECUTABLE}"
    Delete "$INSTDIR\${MARQUE_INSTALLATION}"
    RMDir /r "$LOCALAPPDATA\Agend'agent\webview"
    RMDir "$LOCALAPPDATA\Agend'agent"

    Delete "$SMPROGRAMS\${INFO_PRODUCTNAME}.lnk"
    Delete "$DESKTOP\${INFO_PRODUCTNAME}.lnk"

    !insertmacro wails.deleteUninstaller
    RMDir "$INSTDIR"
SectionEnd
