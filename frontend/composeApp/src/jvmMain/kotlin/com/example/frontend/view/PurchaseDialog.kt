package com.example.frontend.view

import androidx.compose.foundation.layout.*
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import com.example.frontend.model.Flight
import com.example.frontend.model.PurchaseRequest

@Composable
fun PurchaseDialog(
    flight: Flight,
    onDismiss: () -> Unit,
    onPurchase: (PurchaseRequest) -> Unit
) {
    var customerName by remember { mutableStateOf("") }
    var touristNames by remember { mutableStateOf("") }
    var address by remember { mutableStateOf("") }
    var seats by remember { mutableStateOf("1") }

    AlertDialog(
        onDismissRequest = onDismiss,
        title = { Text("Purchase Ticket") },
        text = {
            Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                Text("Flight: ${flight.departureAirport} → ${flight.destinationAirport}")
                Text("Available seats: ${flight.availableSeats}")

                OutlinedTextField(
                    value = customerName,
                    onValueChange = { customerName = it },
                    label = { Text("Customer Name") },
                    singleLine = true,
                    modifier = Modifier.fillMaxWidth()
                )
                OutlinedTextField(
                    value = touristNames,
                    onValueChange = { touristNames = it },
                    label = { Text("Tourist Names") },
                    singleLine = true,
                    modifier = Modifier.fillMaxWidth()
                )
                OutlinedTextField(
                    value = address,
                    onValueChange = { address = it },
                    label = { Text("Billing Address") },
                    singleLine = true,
                    modifier = Modifier.fillMaxWidth()
                )
                OutlinedTextField(
                    value = seats,
                    onValueChange = { seats = it.filter { c -> c.isDigit() } },
                    label = { Text("Number of Seats") },
                    singleLine = true,
                    modifier = Modifier.fillMaxWidth()
                )
            }
        },
        confirmButton = {
            Button(
                onClick = {
                    val seatsInt = seats.toIntOrNull() ?: 0
                    if (customerName.isNotBlank() && seatsInt > 0) {
                        onPurchase(
                            PurchaseRequest(
                                flightId = flight.id,
                                customerName = customerName,
                                touristNames = touristNames,
                                billingAddress = address,
                                seatsReserved = seatsInt
                            )
                        )
                    }
                },
                enabled = customerName.isNotBlank() && (seats.toIntOrNull() ?: 0) > 0
            ) {
                Text("Purchase")
            }
        },
        dismissButton = {
            TextButton(onClick = onDismiss) {
                Text("Cancel")
            }
        }
    )
}
