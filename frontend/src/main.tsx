import { StrictMode } from 'react'
import ReactDOM from 'react-dom/client'
import App from './App'
import { ReduxStore } from './redux/ReduxStore'
import { Provider } from 'react-redux'

ReactDOM.createRoot(document.getElementById('root')!).render(
  <StrictMode>
      <Provider store={ReduxStore}>
          <App />
      </Provider>
  </StrictMode>
    
)