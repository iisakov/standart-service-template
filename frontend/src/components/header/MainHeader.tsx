import React, { useEffect } from "react";

import { AppBar, Toolbar, Typography } from "@mui/material";
import { CheckCircle, Cancel, Autorenew } from "@mui/icons-material";

import { useAppStore } from "../../store/appState/useAppStore";

const MainHeader: React.FC = () => {
  const { apiStatus, apiStatusLoading, checkApiStatus } = useAppStore();

  useEffect(() => {
    checkApiStatus();

    const intervalId = setInterval(() => {
      checkApiStatus();
    }, 15000);

    return () => clearInterval(intervalId);
  }, [checkApiStatus]);

  return (
    <AppBar position="static" elevation={2}>
      <Toolbar>
        <Typography variant="h6" component="div" sx={{ flexGrow: 1 }}>
          Standart servise Dashboard
        </Typography>
        <Typography variant="inherit" component="div" sx={{ pr: 1 }}>
          [by_Artisan]
        </Typography>
        {apiStatusLoading ? (
          <Autorenew color="warning" />
        ) : apiStatus ? (
          <CheckCircle color="info" />
        ) : (
          <Cancel color="error" />
        )}
      </Toolbar>
    </AppBar>
  );
};

export default MainHeader;
