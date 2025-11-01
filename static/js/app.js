// API Base URL
const API_BASE = '/api';

// Current page state
let currentPage = 'search';
let currentPageNum = {
    search: 1,
    routes: 1,
    bookings: 1
};

let currentBooking = null;

// Initialize app
document.addEventListener('DOMContentLoaded', () => {
    setupNavigation();
    setupForms();
    initializeDefaultDate();
    // Wait a bit for date to be set, then load search page
    setTimeout(() => {
        loadPage('search');
    }, 50);
});

// Format date to DDMMYYYY from Date object or input date value
function formatDateDDMMYYYY(dateInput) {
    let date;
    if (typeof dateInput === 'string') {
        // If it's a date string in YYYY-MM-DD format, parse it correctly
        // Parse it as YYYY-MM-DD to avoid timezone issues
        const parts = dateInput.split('-');
        if (parts.length === 3) {
            // Create date in local timezone to avoid UTC conversion issues
            date = new Date(parseInt(parts[0]), parseInt(parts[1]) - 1, parseInt(parts[2]));
        } else {
            date = new Date(dateInput);
        }
    } else {
        date = dateInput;
    }
    
    const day = String(date.getDate()).padStart(2, '0');
    const month = String(date.getMonth() + 1).padStart(2, '0');
    const year = date.getFullYear();
    return day + month + year;
}

// Set default date to November 1st, 2025 (guaranteed to have Bangalore-Chennai route)
function initializeDefaultDate() {
    const dateInput = document.getElementById('date');
    if (dateInput && dateInput.type === 'date') {
        // Always default to November 1st, 2025 to guarantee results
        dateInput.value = '2025-11-01';
    }
}

// Setup navigation
function setupNavigation() {
    const navButtons = document.querySelectorAll('.nav-btn');
    navButtons.forEach(btn => {
        btn.addEventListener('click', () => {
            const page = btn.getAttribute('data-page');
            loadPage(page);
        });
    });
}

// Load a page
function loadPage(page) {
    // Update active button
    document.querySelectorAll('.nav-btn').forEach(btn => {
        btn.classList.remove('active');
        if (btn.getAttribute('data-page') === page) {
            btn.classList.add('active');
        }
    });

    // Show/hide pages
    document.querySelectorAll('.page').forEach(p => {
        p.classList.remove('active');
    });
    document.getElementById(`${page}-page`).classList.add('active');

    currentPage = page;

    // Load data for the page
    switch (page) {
        case 'search':
            // Auto-perform search with default values to show results immediately
            // Wait a bit longer to ensure date input is set
            setTimeout(() => {
                const dateInput = document.getElementById('date');
                if (!dateInput.value) {
                    // If date still not set, set it now
                    dateInput.value = '2025-11-01';
                }
                // Ensure all fields are filled before searching
                const source = document.getElementById('source').value.trim();
                const destination = document.getElementById('destination').value.trim();
                const dateValue = dateInput.value.trim();
                
                if (source && destination && dateValue) {
                    performSearch(1);
                }
            }, 300);
            break;
        case 'routes':
            loadRoutes();
            break;
        case 'bookings':
            loadBookings();
            break;
    }
}

// Setup forms
function setupForms() {
    // Search form
    const searchForm = document.getElementById('search-form');
    if (searchForm) {
        searchForm.addEventListener('submit', (e) => {
            e.preventDefault();
            performSearch(1);
        });
    }

    // Routes filter form
    const routesForm = document.getElementById('routes-filter-form');
    if (routesForm) {
        routesForm.addEventListener('submit', (e) => {
            e.preventDefault();
            loadRoutes(1);
        });
    }
}

// Show/hide loading
function showLoading() {
    document.getElementById('loading').classList.remove('hidden');
}

function hideLoading() {
    document.getElementById('loading').classList.add('hidden');
}

// Perform search
async function performSearch(page = 1) {
    const source = document.getElementById('source').value.trim();
    const destination = document.getElementById('destination').value.trim();
    const dateValue = document.getElementById('date').value.trim();

    if (!source || !destination || !dateValue) {
        showError('Please fill in all fields');
        return;
    }

    // Convert date from YYYY-MM-DD to DDMMYYYY format
    const date = formatDateDDMMYYYY(dateValue);

    showLoading();
    currentPageNum.search = page;

    try {
        const params = new URLSearchParams({
            source,
            destination,
            date,
            page: page.toString(),
            limit: '10'
        });

        const response = await fetch(`${API_BASE}/search?${params}`);
        
        let data;
        const contentType = response.headers.get("content-type");
        if (contentType && contentType.includes("application/json")) {
            data = await response.json();
        } else {
            const text = await response.text();
            throw new Error(text || 'Search failed');
        }

        if (!response.ok) {
            throw new Error(data.error || data.message || 'Search failed');
        }

        displaySearchResults(data);
    } catch (error) {
        showError(error.message);
    } finally {
        hideLoading();
    }
}

// Load routes
async function loadRoutes(page = 1) {
    showLoading();
    currentPageNum.routes = page;

    const source = document.getElementById('routes-source')?.value.trim() || '';
    const destination = document.getElementById('routes-destination')?.value.trim() || '';
    const date = document.getElementById('routes-date')?.value.trim() || '';

    try {
        const params = new URLSearchParams({
            page: page.toString(),
            limit: '10'
        });
        if (source) params.append('source', source);
        if (destination) params.append('destination', destination);
        if (date) params.append('date', date);

        const response = await fetch(`${API_BASE}/routes?${params}`);
        const data = await response.json();

        if (!response.ok) {
            throw new Error(data.error || 'Failed to load routes');
        }

        displayRoutes(data);
    } catch (error) {
        showError(error.message);
    } finally {
        hideLoading();
    }
}

// Load bookings
async function loadBookings(page = 1) {
    showLoading();
    currentPageNum.bookings = page;

    try {
        const params = new URLSearchParams({
            page: page.toString(),
            limit: '10'
        });

        const response = await fetch(`${API_BASE}/bookings?${params}`);
        
        let data;
        const contentType = response.headers.get("content-type");
        if (contentType && contentType.includes("application/json")) {
            data = await response.json();
        } else {
            const text = await response.text();
            throw new Error(text || 'Failed to load bookings');
        }

        if (!response.ok) {
            throw new Error(data.error || data.message || 'Failed to load bookings');
        }

        displayBookings(data);
    } catch (error) {
        showError(error.message);
    } finally {
        hideLoading();
    }
}

// Display search results
function displaySearchResults(data) {
    const container = document.getElementById('search-results');
    if (!data.data || data.data.length === 0) {
        container.innerHTML = '<div class="empty-state"><h3>No buses found</h3><p>Try adjusting your search criteria</p></div>';
        return;
    }

    let html = '';
    data.data.forEach(route => {
        const seatClass = route.available_seats > 5 ? 'seats-available' : 
                         route.available_seats > 0 ? 'seats-low' : 'seats-none';
        
        html += `
            <div class="route-card">
                <div class="route-header">
                    <div class="route-info">
                        <div class="route-cities">${route.source_city} → ${route.destination_city}</div>
                        <div class="route-time">${route.departure_time} | ${route.departure_date}</div>
                    </div>
                    <button class="btn btn-success" onclick="bookRoute(${route.route_id}, '${route.source_city}', '${route.destination_city}', '${route.departure_time}')">
                        Book Now
                    </button>
                </div>
                <div class="route-details">
                    <div class="detail-item">
                        <span class="detail-label">Bus</span>
                        <span class="detail-value">${route.bus_name}</span>
                    </div>
                    <div class="detail-item">
                        <span class="detail-label">Total Seats</span>
                        <span class="detail-value">${route.total_seats}</span>
                    </div>
                    <div class="detail-item">
                        <span class="detail-label">Available Seats</span>
                        <span class="detail-value ${seatClass}">${route.available_seats}</span>
                    </div>
                    <div class="detail-item">
                        <span class="detail-label">Arrival</span>
                        <span class="detail-value">${route.arrival_time} | ${route.arrival_date}</span>
                    </div>
                </div>
            </div>
        `;
    });

    html += createPagination(data, 'performSearch');
    container.innerHTML = html;
}

// Display routes
function displayRoutes(data) {
    const container = document.getElementById('routes-results');
    if (!data.data || data.data.length === 0) {
        container.innerHTML = '<div class="empty-state"><h3>No routes found</h3><p>Try adjusting your filters</p></div>';
        return;
    }

    let html = '';
    data.data.forEach(route => {
        const seatClass = route.available_seats > 5 ? 'seats-available' : 
                         route.available_seats > 0 ? 'seats-low' : 'seats-none';
        
        html += `
            <div class="route-card" data-route-id="${route.route_id}">
                <div class="route-header clickable" onclick="toggleRouteStops(${route.route_id}, event)">
                    <div class="route-info">
                        <div class="route-cities">${route.source_city} → ${route.destination_city}</div>
                        <div class="route-time">${route.departure_time} | ${route.departure_date}</div>
                    </div>
                    <div class="route-actions">
                        <button class="btn btn-secondary expand-btn" onclick="toggleRouteStops(${route.route_id}, event); return false;" title="View Stops">
                            <span class="expand-icon">▼</span>
                        </button>
                        <button class="btn btn-success" onclick="event.stopPropagation(); bookRoute(${route.route_id}, '${route.source_city}', '${route.destination_city}', '${route.departure_time}')">
                            Book Now
                        </button>
                    </div>
                </div>
                <div class="route-details">
                    <div class="detail-item">
                        <span class="detail-label">Bus</span>
                        <span class="detail-value">${route.bus_name}</span>
                    </div>
                    <div class="detail-item">
                        <span class="detail-label">Total Seats</span>
                        <span class="detail-value">${route.total_seats}</span>
                    </div>
                    <div class="detail-item">
                        <span class="detail-label">Available Seats</span>
                        <span class="detail-value ${seatClass}">${route.available_seats}</span>
                    </div>
                    <div class="detail-item">
                        <span class="detail-label">Arrival</span>
                        <span class="detail-value">${route.arrival_time} | ${route.arrival_date}</span>
                    </div>
                </div>
                <div class="route-stops" id="stops-${route.route_id}" style="display: none;">
                    <div class="stops-loading">Loading stops...</div>
                    <div class="stops-content" style="display: none;"></div>
                </div>
            </div>
        `;
    });

    html += createPagination(data, 'loadRoutes');
    container.innerHTML = html;
}

// Toggle route stops display
async function toggleRouteStops(routeId, event) {
    if (event) {
        event.stopPropagation();
    }

    const stopsContainer = document.getElementById(`stops-${routeId}`);
    const stopsContent = stopsContainer.querySelector('.stops-content');
    const stopsLoading = stopsContainer.querySelector('.stops-loading');
    const expandBtn = stopsContainer.closest('.route-card').querySelector('.expand-btn');
    const expandIcon = expandBtn.querySelector('.expand-icon');
    const routeCard = stopsContainer.closest('.route-card');

    // If already expanded, collapse
    if (stopsContainer.style.display !== 'none') {
        stopsContainer.style.display = 'none';
        expandIcon.textContent = '▼';
        routeCard.classList.remove('expanded');
        return;
    }

    // Expand and load stops
    stopsContainer.style.display = 'block';
    stopsContent.style.display = 'none';
    stopsLoading.style.display = 'block';
    expandIcon.textContent = '▲';
    routeCard.classList.add('expanded');

    try {
        const response = await fetch(`${API_BASE}/stops?route_id=${routeId}`);
        const data = await response.json();

        if (!response.ok) {
            throw new Error(data.error || 'Failed to load stops');
        }

        const stops = data.stops || [];
        
        if (stops.length === 0) {
            stopsContent.innerHTML = '<div class="empty-state"><p>No intermediate stops</p></div>';
        } else {
            let stopsHtml = '<div class="stops-header"><h4>Intermediate Stops</h4></div><div class="stops-list">';
            
            stops.forEach((stop, index) => {
                stopsHtml += `
                    <div class="stop-item">
                        <div class="stop-order">${stop.stop_order}</div>
                        <div class="stop-info">
                            <div class="stop-city">${stop.city_name}</div>
                            <div class="stop-time">Arrival: ${stop.arrival_time}</div>
                            <div class="stop-distance">Distance: ${stop.distance_from_source.toFixed(1)} km</div>
                        </div>
                    </div>
                `;
                if (index < stops.length - 1) {
                    stopsHtml += '<div class="stop-connector"></div>';
                }
            });
            
            stopsHtml += '</div>';
            stopsContent.innerHTML = stopsHtml;
        }

        stopsLoading.style.display = 'none';
        stopsContent.style.display = 'block';
    } catch (error) {
        stopsLoading.style.display = 'none';
        stopsContent.innerHTML = `<div class="error-message">${error.message}</div>`;
        stopsContent.style.display = 'block';
    }
}

// Display bookings
function displayBookings(data) {
    const container = document.getElementById('bookings-results');
    if (!data.data || data.data.length === 0) {
        container.innerHTML = '<div class="empty-state"><h3>No bookings found</h3><p>You haven\'t made any bookings yet</p></div>';
        return;
    }

    let html = '';
    data.data.forEach(booking => {
        const statusClass = booking.booking_status === 'confirmed' ? 'seats-available' : 
                           booking.booking_status === 'pending' ? 'seats-low' : 'seats-none';
        
        html += `
            <div class="booking-card">
                <div class="route-header">
                    <div class="route-info">
                        <div class="route-cities">${booking.source_city} → ${booking.destination_city}</div>
                        <div class="route-time">Booked on: ${new Date(booking.created_at).toLocaleString()}</div>
                    </div>
                    <span class="detail-value ${statusClass}">${booking.booking_status.toUpperCase()}</span>
                </div>
                <div class="route-details">
                    <div class="detail-item">
                        <span class="detail-label">Passenger</span>
                        <span class="detail-value">${booking.passenger_name}</span>
                    </div>
                    <div class="detail-item">
                        <span class="detail-label">Seat Number</span>
                        <span class="detail-value">${booking.seat_number}</span>
                    </div>
                    <div class="detail-item">
                        <span class="detail-label">Bus</span>
                        <span class="detail-value">${booking.bus_name}</span>
                    </div>
                    <div class="detail-item">
                        <span class="detail-label">Departure</span>
                        <span class="detail-value">${booking.departure_time} | ${booking.departure_date}</span>
                    </div>
                    ${booking.confirmed_at ? `
                    <div class="detail-item">
                        <span class="detail-label">Confirmed At</span>
                        <span class="detail-value">${new Date(booking.confirmed_at).toLocaleString()}</span>
                    </div>
                    ` : ''}
                </div>
            </div>
        `;
    });

    html += createPagination(data, 'loadBookings');
    container.innerHTML = html;
}

// Create pagination controls
function createPagination(data, callbackFunc) {
    if (data.total_pages <= 1) return '';

    let html = '<div class="pagination">';
    
    // Previous button
    html += `<button ${data.page <= 1 ? 'disabled' : ''} onclick="${callbackFunc}(${data.page - 1})">Previous</button>`;
    
    // Page info
    html += `<span class="pagination-info">Page ${data.page} of ${data.total_pages} (${data.total} total)</span>`;
    
    // Next button
    html += `<button ${data.page >= data.total_pages ? 'disabled' : ''} onclick="${callbackFunc}(${data.page + 1})">Next</button>`;
    
    html += '</div>';
    return html;
}

// Book a route
async function bookRoute(routeId, source, destination, departureTime) {
    const passengerName = prompt('Enter passenger name:');
    if (!passengerName || passengerName.trim() === '') {
        return;
    }

    showLoading();
    try {
        const response = await fetch(`${API_BASE}/book`, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify({
                route_id: routeId,
                passenger_name: passengerName.trim()
            })
        });

        const data = await response.json();
        if (!response.ok) {
            throw new Error(data.error || 'Booking failed');
        }

        // Show confirmation modal
        currentBooking = data;
        showBookingModal(data, source, destination, departureTime);
    } catch (error) {
        showError(error.message);
    } finally {
        hideLoading();
    }
}

// Show booking confirmation modal
function showBookingModal(booking, source, destination, departureTime) {
    const modal = document.getElementById('modal');
    const modalTitle = document.getElementById('modal-title');
    const modalBody = document.getElementById('modal-body');

    modalTitle.textContent = 'Confirm Booking';
    modalBody.innerHTML = `
        <div class="route-card">
            <div class="route-info">
                <div class="route-cities">${source} → ${destination}</div>
                <div class="route-time">Departure: ${departureTime}</div>
            </div>
            <div class="route-details">
                <div class="detail-item">
                    <span class="detail-label">Passenger</span>
                    <span class="detail-value">${booking.passenger_name}</span>
                </div>
                <div class="detail-item">
                    <span class="detail-label">Seat Number</span>
                    <span class="detail-value">${booking.seat_number}</span>
                </div>
                <div class="detail-item">
                    <span class="detail-label">Booking ID</span>
                    <span class="detail-value">${booking.booking_id}</span>
                </div>
            </div>
            <p style="margin-top: 1rem; color: #666;">This booking will expire in 2 minutes if not confirmed.</p>
        </div>
    `;

    modal.classList.remove('hidden');

    // Setup confirm button
    document.getElementById('confirm-btn').onclick = () => confirmBooking(booking.booking_id);
    
    // Setup cancel button
    document.getElementById('cancel-btn').onclick = () => {
        modal.classList.add('hidden');
        currentBooking = null;
    };

    // Close on X
    document.querySelector('.close').onclick = () => {
        modal.classList.add('hidden');
        currentBooking = null;
    };
}

// Confirm booking
async function confirmBooking(bookingId) {
    showLoading();
    try {
        const response = await fetch(`${API_BASE}/book/confirm`, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify({
                booking_id: bookingId
            })
        });

        const data = await response.json();
        if (!response.ok) {
            throw new Error(data.error || 'Confirmation failed');
        }

        // Close modal
        document.getElementById('modal').classList.add('hidden');
        
        // Show success message
        alert('Booking confirmed successfully!');
        
        // Reload bookings page
        if (currentPage === 'bookings') {
            loadBookings(currentPageNum.bookings);
        } else {
            loadPage('bookings');
        }
        
        currentBooking = null;
    } catch (error) {
        showError(error.message);
    } finally {
        hideLoading();
    }
}

// Show error message
function showError(message) {
    const container = document.querySelector('.page.active .results-container');
    if (container) {
        container.innerHTML = `<div class="error-message">${message}</div>`;
    } else {
        alert(message);
    }
}

