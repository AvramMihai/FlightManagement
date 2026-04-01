package com.example.frontend.model

import kotlinx.serialization.Serializable

@Serializable
data class Flight(
    val id: Long,
    val departureTime: String,
    val destinationAirport: String,
    val departureAirport: String,
    val availableSeats: Int
)

@Serializable
data class PurchaseRequest(
    val flightId: Long,
    val customerName: String,
    val touristNames: String,
    val billingAddress: String,
    val seatsReserved: Int
)
