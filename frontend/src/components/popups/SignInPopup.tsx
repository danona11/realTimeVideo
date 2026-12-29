import { type FormEvent, useState } from "react";
import { useAppDispatch, useAppSelector } from "../../redux/ReduxHooks";
import { setUser , clearUser } from "../../redux/ReduxUserSlice";
import { closeSignInPopup } from "../../redux/ReduxPopupSlice";
import { Button, Dialog , DialogActions, DialogContent, DialogTitle } from "@mui/material";
import DebouncedTextField from "../DebouncedTextField";
import { useNavigate } from "react-router-dom";


export default function SignInPopup(){

    const [userName , setUserName] = useState<string>("")
    const [password , setPassword] = useState<string>("")

    const dispatch = useAppDispatch()

//the state of isSignInPopupOpen userSlice will chnage to true when the user fetches unauthorizred
//the whole component will reRun when openPopup value chnges and then the diaSignIui will show
    const SignInPopupOpen = useAppSelector( (state) => state.popup.isSignInPopupOpen )

    const nav = useNavigate()

    const handleSignIn = async (e: FormEvent<HTMLFormElement>) => {
            
        e.preventDefault();     //the page wont refresh when pressing SignIn
        
        try{    
            const responce = await fetch( `${import.meta.env.VITE_API_URL}/SignIn`,{
                method: "POST" , 
                
                headers: { "Content-Type" : "application/json"}, 
                
                body: JSON.stringify({
                    UserName: userName,
                    Password: password
                }),

                credentials: "include"
            })
            
            const data = await responce.json()  //SignIn controller sends a json with username and permissions

            if (responce.ok) {  //authorized user
                dispatch( setUser({ userName: data.user.UserName , permissions: data.user.Permissions }) ) 
                dispatch(closeSignInPopup())

                setUserName("")  //clear the input fields for next time the popup opens
                setPassword("")
            }

            else{
                console.log('invalid username or password');
            }               
        }
        
        catch(error){
            console.error("network error", error);
        }
    }

    //in case the user can't SignIn - exit to SignIn page
    const cantSignIn = () => {

        dispatch( clearUser() )

        dispatch(closeSignInPopup())// Closes the popup

        nav('/SignIn')
    }

    return (   
        <Dialog
            open={ SignInPopupOpen } 
            onClose={ (reason) => { if(reason === 'backdropClick' || reason === 'escapeKeyDown') return }}    //closing the popup through pressing outside it or pressing esc wont close the popup(onclose(return))
            aria-labelledby="SignIn-diaSignItitle"
            aria-describedby="SignIn-diaSignIdescription"
            maxWidth='xs'
        >
            
            <DialogTitle id="SignIn-diaSignItitle">
                token expired - confirm user
            </DialogTitle>

            <form className="SignIn-page" onSubmit={handleSignIn} style= {{maxWidth: '400px', maxHeight:'300px' ,margin: '0 auto', padding: '20px' , textAlign: 'center'}}>
                
                <DialogContent>
                                            
                    <DebouncedTextField 
                        label="user name:"
                        type="text"
                        setValue={setUserName}
                    />
        
                    <DebouncedTextField 
                        label="password:"
                        type="password"
                        setValue={setPassword}
                    />

                </DialogContent>        

                <DialogActions sx={{ justifyContent:'space-between'}}> 
                    
                    <Button onClick={cantSignIn} color="error">
                        can't SignIin: SignIout
                    </Button>

                    <Button type="submit" variant="contained">
                        SignIin
                    </Button>
        
                </DialogActions>

            </form>

        </Dialog>

    )
}
