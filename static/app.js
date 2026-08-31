document.addEventListener('DOMContentLoaded', () => {
    // DOM Elements
    const elCard = document.getElementById('thermostat-card');
    const elCurrentTemp = document.getElementById('current-temp');
    const elTargetTemp = document.getElementById('target-temp');
    const elProgress = document.getElementById('dial-progress');
    
    const btnUp = document.getElementById('btn-up');
    const btnDown = document.getElementById('btn-down');
    
    const btnHeat = document.getElementById('btn-heat');
    const btnCool = document.getElementById('btn-cool');
    const btnOff = document.getElementById('btn-off');

    const MAX_TEMP = 35;
    const MIN_TEMP = 10;
    const CIRCUMFERENCE = 565; // 2 * pi * 90

    // Local State
    let currentTemp = 0;
    let targetTemp = 0;
    let mode = 'off'; // 'heat', 'cool', 'off'

    // Poll interval
    setInterval(fetchState, 1000);
    fetchState(); // initial fetch

    // Events
    btnUp.addEventListener('click', () => {
        if (targetTemp < MAX_TEMP) {
            targetTemp++;
            updateUI();
            postTargetTemp(targetTemp);
        }
    });

    btnDown.addEventListener('click', () => {
        if (targetTemp > MIN_TEMP) {
            targetTemp--;
            updateUI();
            postTargetTemp(targetTemp);
        }
    });

    btnHeat.addEventListener('click', () => setMode('heat'));
    btnCool.addEventListener('click', () => setMode('cool'));
    btnOff.addEventListener('click', () => setMode('off'));

    // Actions
    function setMode(newMode) {
        mode = newMode;
        updateUI();
        postMode(newMode);
    }

    function updateUI() {
        elCurrentTemp.textContent = currentTemp.toFixed(1);
        elTargetTemp.textContent = targetTemp.toFixed(1);

        // Update classes for colors
        elCard.className = 'thermostat-card';
        if (mode !== 'off') {
            elCard.classList.add(`mode-${mode}`);
        }

        // Update active button
        btnHeat.classList.toggle('active', mode === 'heat');
        btnCool.classList.toggle('active', mode === 'cool');
        btnOff.classList.toggle('active', mode === 'off');

        // Update SVG Progress
        // Calculate percentage of current temp between min and max
        let tempRange = MAX_TEMP - MIN_TEMP;
        let tempPercentage = (currentTemp - MIN_TEMP) / tempRange;
        // Clamp
        if (tempPercentage < 0) tempPercentage = 0;
        if (tempPercentage > 1) tempPercentage = 1;

        let offset = CIRCUMFERENCE - (tempPercentage * CIRCUMFERENCE);
        elProgress.style.strokeDashoffset = offset;
    }

    const elBanner = document.getElementById('connection-banner');

    // API Calls
    async function fetchState() {
        try {
            const res = await fetch('/api/state');
            if (!res.ok) throw new Error('API Error');
            const data = await res.json();
            
            // Si nos reconectamos, ocultamos el banner
            if (!elBanner.classList.contains('hidden')) {
                elBanner.classList.add('hidden');
                elCard.style.opacity = '1';
            }

            currentTemp = data.current_temp;
            targetTemp = data.target_temp;
            mode = data.mode;
            updateUI();
        } catch (e) {
            console.error('Error fetching state', e);
            // Mostrar banner de desconexión
            elBanner.classList.remove('hidden');
            elCard.style.opacity = '0.5';
        }
    }

    async function postTargetTemp(temp) {
        try {
            await fetch('/api/set_target', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ target_temp: temp })
            });
            fetchState(); // refresh immediately
        } catch (e) {
            console.error('Error setting temp', e);
        }
    }

    async function postMode(newMode) {
        try {
            await fetch('/api/set_mode', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ mode: newMode })
            });
            fetchState(); // refresh immediately
        } catch (e) {
            console.error('Error setting mode', e);
        }
    }
});
