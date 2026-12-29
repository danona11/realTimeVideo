export default interface PopupsState{
    isSignInPopupOpen: boolean
    SnackBarOpen: boolean
    SnackBarSeverity: "error" | "success" | "info" | "warning"
    SnackBarMessage: string
}