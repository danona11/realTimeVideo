import { type PayloadAction , createSlice } from '@reduxjs/toolkit'
import type PopupsState from '../interfaces/PopupsStateInterface';
//holds all the global users states:
//if user refreshes the ram gets wiped -> store gets inital state

const initialState: PopupsState = {
    isSignInPopupOpen: false ,
    SnackBarOpen: false ,
    SnackBarSeverity: "error" ,
    SnackBarMessage: 'set snackbar message' ,
}

export const popupsSlice = createSlice({
    name: 'popup',

    initialState,

    reducers:{  //change the old state by passing the action and the old state into a new object

        openSignInPopup: (state) => {    //when validate returns unauthorized - popup the login request
            state.isSignInPopupOpen = true
        },

        closeSignInPopup: (state) => {
            state.isSignInPopupOpen = false
        },
        
        openSnackBar: (state , action: PayloadAction<{ message: string , severity: "error" | "success" }>) => {
            
            state.SnackBarOpen = true
            state.SnackBarMessage = action.payload.message
            state.SnackBarSeverity = action.payload.severity

        },

        closeSnackBar: ( state ) => {

            state.SnackBarOpen = false

        },
    }
})

export const { openSignInPopup , closeSignInPopup , openSnackBar , closeSnackBar } = popupsSlice.actions;
export default popupsSlice.reducer;