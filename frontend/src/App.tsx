import {
  Container,
  createTheme,
  ThemeProvider,
  CssBaseline,
  Box,
} from "@mui/material";

import MainHeader from "./components/header/MainHeader";

const App: React.FC = () => {
  return (
    <Box sx={{ flexGrow: 1 }}>
      <MainHeader />
      <Container maxWidth={false} sx={{ mt: 0 }}></Container>
    </Box>
  );
};

export default App;
