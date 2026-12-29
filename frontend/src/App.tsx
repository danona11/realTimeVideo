import { Route, Routes } from "react-router-dom";
import SignInPage from './pages/SignInPage'
import SignUpPage from './pages/SignUpPage';
import SignInPopup from "./components/popups/SignInPopup";
import { SnackBar } from "./components/AlertSnackBar"

export default function App() {

    return (
        
        <Routes>

            <Route path="/signIn" element={<SignInPage />} />
            <Route path="/" element={<SignInPage />} />
            <Route path="/signUp" element={<SignUpPage />} />

            <SignInPopup />
            <SnackBar/>
            
        </Routes>
    )
}
