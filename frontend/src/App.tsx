import { BrowserRouter, Route, Routes } from "react-router-dom";
import SignInPage from './pages/SignInPage'
import SignUpPage from './pages/SignUpPage';
import SignInPopup from "./components/popups/SignInPopup";
import { SnackBar } from "./components/AlertSnackBar"

export default function App() {

    return (
        
        <BrowserRouter>

            <Routes>
                <Route path="/login" element={<SignInPage />} />
                <Route path="/" element={<SignInPage />} />
                <Route path="/signUp" element={<SignUpPage />} />
            </Routes>

            <SignInPopup />
            <SnackBar />

        </BrowserRouter>
    )
}
