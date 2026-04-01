package com.example.frontend

import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.lifecycle.viewmodel.compose.viewModel
import com.example.frontend.store.FlightStore
import com.example.frontend.view.FlightListScreen

@Composable
fun App() {
    val store: FlightStore = viewModel { FlightStore() }
    val state by store.state.collectAsState()

    MaterialTheme {
        FlightListScreen(
            state = state,
            onIntent = store::processIntent
        )
    }
}