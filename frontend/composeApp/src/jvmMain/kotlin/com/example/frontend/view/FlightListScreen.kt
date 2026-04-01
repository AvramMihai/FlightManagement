package com.example.frontend.view

import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import com.example.frontend.model.Flight
import com.example.frontend.model.FlightIntent
import com.example.frontend.model.FlightState

@Composable
fun FlightListScreen(
    state: FlightState,
    onIntent: (FlightIntent) -> Unit
) {
    var selectedFlight by remember { mutableStateOf<Flight?>(null) }
    var searchDestination by remember { mutableStateOf("") }
    var searchDate by remember { mutableStateOf("") }

    Column(modifier = Modifier.fillMaxSize().padding(16.dp)) {
        // Search section
        Text("Search Flights", style = MaterialTheme.typography.titleMedium)
        Spacer(modifier = Modifier.height(8.dp))

        Row(
            modifier = Modifier.fillMaxWidth(),
            horizontalArrangement = Arrangement.spacedBy(8.dp),
            verticalAlignment = Alignment.CenterVertically
        ) {
            OutlinedTextField(
                value = searchDestination,
                onValueChange = { searchDestination = it },
                label = { Text("Destination") },
                modifier = Modifier.weight(1f),
                singleLine = true
            )
            OutlinedTextField(
                value = searchDate,
                onValueChange = { searchDate = it },
                label = { Text("Date (YYYY-MM-DD)") },
                modifier = Modifier.weight(1f),
                singleLine = true
            )
            Button(
                onClick = { onIntent(FlightIntent.SearchFlights(searchDestination, searchDate)) },
                enabled = searchDestination.isNotBlank() && searchDate.isNotBlank()
            ) {
                Text("Search")
            }
            if (state.searchResults != null) {
                OutlinedButton(onClick = { onIntent(FlightIntent.ClearSearch) }) {
                    Text("Clear")
                }
            }
        }

        Spacer(modifier = Modifier.height(16.dp))

        // Error
        if (state.error != null) {
            Text("Error: ${state.error}", color = MaterialTheme.colorScheme.error)
            Spacer(modifier = Modifier.height(8.dp))
        }

        // Loading
        if (state.isLoading) {
            LinearProgressIndicator(modifier = Modifier.fillMaxWidth())
            Spacer(modifier = Modifier.height(8.dp))
        }

        // Flights
        val displayFlights = state.searchResults ?: state.flights
        val title = if (state.searchResults != null) "Search Results" else "Available Flights"

        Text(title, style = MaterialTheme.typography.titleMedium)
        Spacer(modifier = Modifier.height(8.dp))

        // Table header
        Row(
            modifier = Modifier.fillMaxWidth().padding(horizontal = 8.dp),
            horizontalArrangement = Arrangement.spacedBy(8.dp)
        ) {
            Text("From", modifier = Modifier.weight(1f), style = MaterialTheme.typography.labelLarge)
            Text("To", modifier = Modifier.weight(1f), style = MaterialTheme.typography.labelLarge)
            Text("Departure", modifier = Modifier.weight(1.5f), style = MaterialTheme.typography.labelLarge)
            Text("Seats", modifier = Modifier.weight(0.5f), style = MaterialTheme.typography.labelLarge)
            Spacer(modifier = Modifier.weight(0.7f))
        }

        HorizontalDivider()

        if (displayFlights.isEmpty()) {
            Box(
                modifier = Modifier.fillMaxWidth().padding(32.dp),
                contentAlignment = Alignment.Center
            ) {
                Text("No flights found")
            }
        } else {
            LazyColumn(modifier = Modifier.fillMaxSize()) {
                items(displayFlights) { flight ->
                    FlightRow(flight = flight) { selectedFlight = flight }
                    HorizontalDivider()
                }
            }
        }
    }

    // Purchase dialog
    if (selectedFlight != null) {
        PurchaseDialog(
            flight = selectedFlight!!,
            onDismiss = { selectedFlight = null },
            onPurchase = { request ->
                onIntent(FlightIntent.PurchaseTicket(request))
                selectedFlight = null
            }
        )
    }

    // Purchase success dialog
    if (state.purchaseSuccess) {
        AlertDialog(
            onDismissRequest = { onIntent(FlightIntent.DismissPurchaseSuccess) },
            confirmButton = {
                TextButton(onClick = { onIntent(FlightIntent.DismissPurchaseSuccess) }) {
                    Text("OK")
                }
            },
            title = { Text("Success") },
            text = { Text("Ticket purchased successfully!") }
        )
    }
}

@Composable
fun FlightRow(flight: Flight, onBuy: () -> Unit) {
    Row(
        modifier = Modifier.fillMaxWidth().padding(8.dp),
        horizontalArrangement = Arrangement.spacedBy(8.dp),
        verticalAlignment = Alignment.CenterVertically
    ) {
        Text(flight.departureAirport, modifier = Modifier.weight(1f))
        Text(flight.destinationAirport, modifier = Modifier.weight(1f))
        Text(formatTime(flight.departureTime), modifier = Modifier.weight(1.5f))
        Text("${flight.availableSeats}", modifier = Modifier.weight(0.5f))
        Button(onClick = onBuy, modifier = Modifier.weight(0.7f)) {
            Text("Buy")
        }
    }
}

private fun formatTime(isoTime: String): String {
    return isoTime.take(19).replace("T", " ")
}
