import Snackbar, { type SnackbarCloseReason } from '@mui/material/Snackbar';
import { useAppDispatch , useAppSelector } from '../redux/ReduxHooks';
import { closeSnackBar } from '../redux/ReduxPopupSlice';
import { Alert } from '@mui/material';


export const SnackBar = () => {

    const dispatch = useAppDispatch()

    const severity  = useAppSelector( (state:any) => state.popup.SnackBarSeverity )
    const open      = useAppSelector( (state:any) => state.popup.SnackBarOpen )
    const message   = useAppSelector( (state:any) => state.popup.SnackBarMessage )

    const handleClose = ( _event: React.SyntheticEvent | Event, reason?: SnackbarCloseReason ) => {
       
        if (reason === 'clickaway') return

        dispatch( closeSnackBar() )
    }

    return (
        <Snackbar
            open={ open }
            autoHideDuration={4000} //closes after 4secs
            onClose={handleClose}
            anchorOrigin={{ vertical: 'top', horizontal: 'center' }}
        >
            <Alert onClose={handleClose} severity={ severity } >
                {message}
            </Alert>

        </Snackbar>
    )
}
