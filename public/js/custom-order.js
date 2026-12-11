let currentStep = 1;
const totalSteps = 5;
let formData = {};
let draftId = null;
let draftLoaded = false;

// Show the reset confirmation modal
function confirmReset() {
    const modal = document.getElementById('resetModal');
    const content = document.getElementById('resetModalContent');
    if (modal && content) {
        modal.classList.remove('hidden');
        // Trigger animation
        requestAnimationFrame(() => {
            content.classList.remove('scale-95', 'opacity-0');
            content.classList.add('scale-100', 'opacity-100');
        });
        // Prevent body scroll
        document.body.style.overflow = 'hidden';
    }
}

// Close the reset confirmation modal
function closeResetModal() {
    const modal = document.getElementById('resetModal');
    const content = document.getElementById('resetModalContent');
    if (modal && content) {
        content.classList.remove('scale-100', 'opacity-100');
        content.classList.add('scale-95', 'opacity-0');
        setTimeout(() => {
            modal.classList.add('hidden');
            document.body.style.overflow = '';
        }, 200);
    }
}

// Called when user confirms reset in modal
function confirmResetAction() {
    closeResetModal();
    resetForm();
}

// Close modal on Escape key
document.addEventListener('keydown', function(e) {
    if (e.key === 'Escape') {
        const modal = document.getElementById('resetModal');
        if (modal && !modal.classList.contains('hidden')) {
            closeResetModal();
        }
    }
});

// Reset the form and clear the draft
async function resetForm() {
    // Clear draft on server first
    if (draftId) {
        try {
            await fetch('/api/custom/draft', {
                method: 'DELETE'
            });
        } catch (error) {
            console.error('Error deleting draft:', error);
        }
    }

    // Reload the page to get a completely fresh start
    // This ensures all state is properly reset and no draft is loaded
    window.location.reload();
}

// Load existing draft on page load
async function loadDraft() {
    try {
        // Check if there's a resume parameter in the URL (from recovery email)
        const urlParams = new URLSearchParams(window.location.search);
        const resumeId = urlParams.get('resume');

        let response;
        if (resumeId) {
            // Load draft by ID (from recovery email link)
            response = await fetch(`/api/custom/draft/${resumeId}`);
            if (response.status === 410) {
                // Draft already completed
                alert('This quote has already been submitted. Starting a new quote.');
                // Clear the resume parameter from URL
                window.history.replaceState({}, '', '/custom');
                response = await fetch('/api/custom/draft');
            } else if (!response.ok) {
                console.error('Failed to load draft by ID, falling back to session draft');
                response = await fetch('/api/custom/draft');
            }
        } else {
            response = await fetch('/api/custom/draft');
        }

        if (!response.ok) return;

        const data = await response.json();

        // Pre-fill user info from Clerk if logged in
        if (data.user) {
            const nameField = document.getElementById('name');
            const emailField = document.getElementById('email');
            if (nameField && !nameField.value) nameField.value = data.user.name || '';
            if (emailField && !emailField.value) emailField.value = data.user.email || '';
        }

        // Restore draft if exists
        if (data.draft && data.draft.id) {
            draftId = data.draft.id;
            restoreFormState(data.draft);

            // Go to the saved step
            const savedStep = data.draft.current_step || 1;
            if (savedStep > 1) {
                goToStep(savedStep);
            }
            draftLoaded = true;

            // Clear the resume parameter from URL after loading
            if (resumeId) {
                window.history.replaceState({}, '', '/custom');
            }
        }
    } catch (error) {
        console.error('Error loading draft:', error);
    }
}

// Old project type keys from earlier versions of the form
const legacyProjectTypes = { prototype: 'part' };

function setValue(id, value) {
    const el = document.getElementById(id);
    if (el && value !== undefined && value !== null && value !== '') el.value = value;
}

// Restore form state from draft data
function restoreFormState(draft) {
    if (draft.project_type) {
        const type = legacyProjectTypes[draft.project_type] || draft.project_type;
        const card = document.querySelector(`[data-project-type="${type}"]`);
        if (card) {
            selectProjectType(type, card);
        } else {
            formData.projectType = type;
        }
    }

    setValue('name', draft.name);
    setValue('email', draft.email);
    setValue('phone', draft.phone);
    setValue('business-name', draft.business_name);
    formData.name = draft.name || '';
    formData.email = draft.email || '';

    if (draft.material) {
        updateMaterial(draft.material);
    }
    if (draft.quantity) setValue('quantity', draft.quantity);
    setValue('size', draft.size);
    setValue('color', draft.color);
    setValue('budget', draft.budget);
    setValue('needed-by', draft.needed_by);
    setValue('ship-to', draft.ship_to);
    setValue('description', draft.description);

    const services = (draft.services || '').split(',');
    document.getElementById('service-branding').checked = services.includes('branding');
    document.getElementById('service-assembly').checked = services.includes('assembly');
    document.getElementById('need-design').checked = !!draft.need_design;

    collectAllFormData();
}

// Go to a specific step
function goToStep(targetStep) {
    const steps = document.querySelectorAll('.step-content');
    const prevBtn = document.getElementById('prevBtn');
    const nextBtn = document.getElementById('nextBtn');
    const submitBtn = document.getElementById('submitBtn');
    const resetBtn = document.getElementById('resetBtn');

    // Hide current step
    steps[currentStep - 1].classList.add('hidden');

    // Update step
    currentStep = targetStep;

    // Show new step
    steps[currentStep - 1].classList.remove('hidden');

    // Update progress bar
    updateProgressBar(currentStep);

    // Update buttons
    if (currentStep === 1) {
        prevBtn.classList.add('hidden');
        resetBtn.classList.add('hidden');
    } else {
        prevBtn.classList.remove('hidden');
        resetBtn.classList.remove('hidden');
    }

    if (currentStep === totalSteps) {
        nextBtn.classList.add('hidden');
        submitBtn.classList.remove('hidden');
        populateReviewStep();
    } else {
        nextBtn.classList.remove('hidden');
        submitBtn.classList.add('hidden');
    }

    // Hide/show hero header based on step
    const heroHeader = document.getElementById('hero-header');
    if (heroHeader) {
        if (currentStep === 1) {
            heroHeader.classList.remove('hidden');
        } else {
            heroHeader.classList.add('hidden');
        }
    }
}

// Save draft to server
async function saveDraft(step) {
    collectAllFormData();
    const draftData = {
        step: step,
        project_type: formData.projectType || '',
        name: formData.name,
        email: formData.email,
        phone: formData.phone,
        business_name: formData.businessName,
        quantity: formData.quantity,
        material: formData.material || '',
        size: formData.size,
        color: formData.color,
        budget: formData.budget,
        needed_by: formData.neededBy,
        ship_to: formData.shipTo,
        services: formData.services,
        description: formData.description,
        need_design: formData.needDesign
    };

    try {
        const response = await fetch('/api/custom/draft', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(draftData)
        });

        if (response.ok) {
            const result = await response.json();
            if (result.draft_id) {
                draftId = result.draft_id;
            }
        }
    } catch (error) {
        console.error('Error saving draft:', error);
    }
}

// Helper function to show inline error message
function showError(elementId, message) {
    // Remove any existing error for this element
    clearError(elementId);

    const element = document.getElementById(elementId);
    if (!element) {
        // For step-level errors (like project type), show at step level
        const stepContainer = document.getElementById(`step-${currentStep}`);
        if (stepContainer) {
            const errorDiv = document.createElement('div');
            errorDiv.id = `error-${elementId}`;
            errorDiv.className = 'error-message bg-red-500/20 border border-red-500/50 text-red-300 px-4 py-3 rounded-lg mb-4 flex items-center gap-2';
            errorDiv.innerHTML = `<svg class="w-5 h-5 flex-shrink-0" fill="currentColor" viewBox="0 0 20 20"><path fill-rule="evenodd" d="M18 10a8 8 0 11-16 0 8 8 0 0116 0zm-7 4a1 1 0 11-2 0 1 1 0 012 0zm-1-9a1 1 0 00-1 1v4a1 1 0 102 0V6a1 1 0 00-1-1z" clip-rule="evenodd"></path></svg><span>${message}</span>`;
            stepContainer.insertBefore(errorDiv, stepContainer.firstChild.nextSibling);
        }
        return;
    }

    // Add error styling to the input
    element.classList.add('border-red-500', 'ring-2', 'ring-red-500/50');

    // Create error message element
    const errorDiv = document.createElement('div');
    errorDiv.id = `error-${elementId}`;
    errorDiv.className = 'error-message text-red-400 text-sm mt-1 flex items-center gap-1';
    errorDiv.innerHTML = `<svg class="w-4 h-4 flex-shrink-0" fill="currentColor" viewBox="0 0 20 20"><path fill-rule="evenodd" d="M18 10a8 8 0 11-16 0 8 8 0 0116 0zm-7 4a1 1 0 11-2 0 1 1 0 012 0zm-1-9a1 1 0 00-1 1v4a1 1 0 102 0V6a1 1 0 00-1-1z" clip-rule="evenodd"></path></svg><span>${message}</span>`;

    // Insert after the element
    element.parentNode.insertBefore(errorDiv, element.nextSibling);

    // Focus the element
    element.focus();
}

// Helper function to clear error message
function clearError(elementId) {
    const errorDiv = document.getElementById(`error-${elementId}`);
    if (errorDiv) {
        errorDiv.remove();
    }

    const element = document.getElementById(elementId);
    if (element) {
        element.classList.remove('border-red-500', 'ring-2', 'ring-red-500/50');
    }
}

// Clear all errors in current step
function clearAllErrors() {
    document.querySelectorAll('.error-message').forEach(el => el.remove());
    document.querySelectorAll('.border-red-500').forEach(el => {
        el.classList.remove('border-red-500', 'ring-2', 'ring-red-500/50');
    });
}

function changeStep(n) {
    const steps = document.querySelectorAll('.step-content');
    const prevBtn = document.getElementById('prevBtn');
    const nextBtn = document.getElementById('nextBtn');
    const submitBtn = document.getElementById('submitBtn');
    const resetBtn = document.getElementById('resetBtn');

    // Clear previous errors
    clearAllErrors();

    // Validate current step before moving forward
    if (n > 0 && !validateCurrentStep()) {
        return;
    }

    // Collect form data from current step before leaving
    collectCurrentStepData();

    // Save draft when moving forward
    if (n > 0) {
        saveDraft(currentStep);

        // Track step progression with GA4
        if (typeof Analytics !== 'undefined') {
            Analytics.customOrderStep(currentStep + n, {
                project_type: formData.projectType || ''
            });
        }
    }

    // Hide current step
    steps[currentStep - 1].classList.add('hidden');

    // Update step
    currentStep += n;

    // Ensure step is within bounds
    if (currentStep < 1) currentStep = 1;
    if (currentStep > totalSteps) currentStep = totalSteps;

    // Show new step
    steps[currentStep - 1].classList.remove('hidden');

    // Update progress bar
    updateProgressBar(currentStep);

    // Update buttons
    if (currentStep === 1) {
        prevBtn.classList.add('hidden');
        resetBtn.classList.add('hidden');
    } else {
        prevBtn.classList.remove('hidden');
        resetBtn.classList.remove('hidden');
    }

    if (currentStep === totalSteps) {
        nextBtn.classList.add('hidden');
        submitBtn.classList.remove('hidden');
        populateReviewStep();
    } else {
        nextBtn.classList.remove('hidden');
        submitBtn.classList.add('hidden');
    }

    // Hide/show hero header based on step
    const heroHeader = document.getElementById('hero-header');
    if (heroHeader) {
        if (currentStep === 1) {
            heroHeader.classList.remove('hidden');
        } else {
            heroHeader.classList.add('hidden');
        }
    }

    // Scroll to top of progress bar for smooth transition
    const progressBar = document.querySelector('.progress-step')?.parentElement;
    if (progressBar) {
        progressBar.scrollIntoView({ behavior: 'smooth', block: 'start' });
    }
}

function validateCurrentStep() {
    let isValid = true;

    switch (currentStep) {
        case 1: // Project Type
            if (!formData.projectType) {
                showError('project-type', 'Please choose what you need before continuing.');
                isValid = false;
            }
            break;
        case 2: { // Contact
            const name = document.getElementById('name')?.value?.trim();
            const email = document.getElementById('email')?.value?.trim();

            if (!name) {
                showError('name', 'Please enter your name.');
                isValid = false;
            }
            if (!email) {
                showError('email', 'Please enter your email address.');
                isValid = false;
            } else if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email)) {
                showError('email', 'Please enter a valid email address.');
                isValid = false;
            }
            break;
        }
        case 3: // File - optional
            break;
        case 4: { // Details
            const qty = Number(document.getElementById('quantity')?.value);
            if (!Number.isInteger(qty) || qty < 1 || qty > 1000000) {
                showError('quantity', 'Please enter a quantity of at least 1.');
                isValid = false;
            }
            if (!document.getElementById('description')?.value?.trim()) {
                showError('description', 'Please describe your project so we can quote it.');
                isValid = false;
            }
            break;
        }
    }
    return isValid;
}

function fieldValue(id) {
    return document.getElementById(id)?.value?.trim() || '';
}

function collectCurrentStepData() {
    collectAllFormData();
}

function collectAllFormData() {
    formData.name = fieldValue('name');
    formData.email = fieldValue('email');
    formData.phone = fieldValue('phone');
    formData.businessName = fieldValue('business-name');
    formData.needDesign = document.getElementById('need-design')?.checked || false;
    formData.quantity = parseInt(fieldValue('quantity'), 10) || 1;
    formData.size = fieldValue('size');
    formData.color = fieldValue('color');
    formData.budget = fieldValue('budget');
    formData.neededBy = fieldValue('needed-by');
    formData.shipTo = fieldValue('ship-to');
    formData.description = fieldValue('description');
    const services = [];
    if (document.getElementById('service-branding')?.checked) services.push('branding');
    if (document.getElementById('service-assembly')?.checked) services.push('assembly');
    formData.services = services.join(',');
    formData.termsAccepted = document.getElementById('terms')?.checked || false;
}

function updateProgressBar(step) {
    const progressSteps = document.querySelectorAll('.progress-step');
    const progressBar = document.querySelector('.progress-bar-fill');

    progressSteps.forEach((el, index) => {
        if (index < step) {
            el.classList.add('completed');
            el.classList.remove('active');
        } else if (index === step - 1) {
            el.classList.add('active');
            el.classList.remove('completed');
        } else {
            el.classList.remove('active', 'completed');
        }
    });

    // Update progress bar width
    const progressPercentage = ((step - 1) / (totalSteps - 1)) * 100;
    progressBar.style.width = progressPercentage + '%';
}

function selectProjectType(type, element) {
    formData.projectType = type;

    // Track step 1 (project type selection) with GA4
    if (typeof Analytics !== 'undefined') {
        Analytics.customOrderStep(1, {
            project_type: type
        });
    }

    // Clear any project type error
    clearError('project-type');

    // Update UI to show selection - clear all cards first
    const allCards = document.querySelectorAll('.project-type-card');
    allCards.forEach(card => {
        card.style.borderColor = '';
        card.style.backgroundColor = '';
        card.style.boxShadow = '';
        card.style.transform = '';
    });

    // Use the passed element directly, or try to find by data attribute as fallback
    let selectedCard = element;
    if (!selectedCard) {
        selectedCard = document.querySelector(`[data-project-type="${type}"]`);
    }
    // If we clicked on a child element (like the emoji, h3, or p), traverse up to find the card
    if (selectedCard && !selectedCard.classList.contains('project-type-card')) {
        selectedCard = selectedCard.closest('.project-type-card');
    }

    if (selectedCard) {
        selectedCard.style.borderColor = '#10b981';
        selectedCard.style.backgroundColor = 'rgba(16, 185, 129, 0.15)';
        selectedCard.style.boxShadow = '0 0 0 3px rgba(16, 185, 129, 0.5)';
        selectedCard.style.transform = 'scale(1.02)';
    }
}

function handleFileUpload(event) {
    const file = event.target.files[0];
    if (!file) return;

    // Clear any previous file errors
    clearError('model-file');

    // Validate file size (50MB max)
    const maxSize = 50 * 1024 * 1024;
    if (file.size > maxSize) {
        showError('model-file', 'File size must be less than 50MB.');
        event.target.value = '';
        return;
    }

    // Validate file type
    const allowedExtensions = ['.stl', '.obj', '.3mf', '.step', '.stp'];
    const ext = '.' + file.name.split('.').pop().toLowerCase();
    if (!allowedExtensions.includes(ext)) {
        showError('model-file', 'Please upload a valid 3D model file (.stl, .obj, .3mf, .step, .stp).');
        event.target.value = '';
        return;
    }

    formData.modelFile = file;
    document.getElementById('file-name').textContent = file.name;
    document.getElementById('file-info').classList.remove('hidden');
}

function updateMaterial(material) {
    formData.material = material;
    clearError('material');

    document.querySelectorAll('.material-btn').forEach(btn => {
        btn.style.borderColor = '';
        btn.style.boxShadow = '';
        btn.style.backgroundColor = '';
    });
    const selectedBtn = document.querySelector(`[data-material="${material}"]`);
    if (selectedBtn) {
        selectedBtn.style.borderColor = '#3b82f6';
        selectedBtn.style.boxShadow = '0 0 0 3px rgba(59, 130, 246, 0.5)';
        selectedBtn.style.backgroundColor = 'rgba(59, 130, 246, 0.1)';
    }
}

const projectTypeNames = {
    file: 'Print my 3D file',
    part: 'Part or replacement',
    figurine: 'Figurine or collectible',
    branded: 'Branded or promotional',
    decorative: 'Gift or home decor',
    custom: 'Something else'
};

const materialNames = {
    'not-sure': 'Not sure, recommend one',
    pla: 'PLA',
    petg: 'PETG',
    'abs-asa': 'ABS or ASA',
    tpu: 'TPU',
    'carbon-fiber': 'Carbon fiber'
};

function setReviewRow(id, value) {
    const el = document.getElementById(id);
    const row = document.getElementById(id + '-row');
    if (el) el.textContent = value || '';
    if (row) row.classList.toggle('hidden', !value);
}

function populateReviewStep() {
    collectAllFormData();

    const extras = [];
    if (formData.services.includes('branding')) extras.push('Logo or text');
    if (formData.services.includes('assembly')) extras.push('Assembly');
    if (formData.needDesign) extras.push('Design help');

    let neededBy = '';
    if (formData.neededBy) {
        const d = new Date(formData.neededBy + 'T12:00:00');
        neededBy = isNaN(d) ? formData.neededBy : d.toLocaleDateString(undefined, { month: 'long', day: 'numeric', year: 'numeric' });
    }

    const refImages = document.getElementById('reference-images');
    const imageCount = refImages?.files?.length || 0;

    setReviewRow('review-project-type', projectTypeNames[formData.projectType] || formData.projectType);
    setReviewRow('review-quantity', formData.quantity.toLocaleString());
    setReviewRow('review-material', materialNames[formData.material] || formData.material || 'Not sure, recommend one');
    setReviewRow('review-size', formData.size);
    setReviewRow('review-color', formData.color);
    setReviewRow('review-options', extras.join(', '));
    setReviewRow('review-needed-by', neededBy);
    setReviewRow('review-ship-to', formData.shipTo);
    setReviewRow('review-budget', formData.budget);
    setReviewRow('review-file', formData.modelFile ? formData.modelFile.name : '');
    setReviewRow('review-reference-images', imageCount ? imageCount + (imageCount > 1 ? ' photos' : ' photo') : '');
    setReviewRow('review-name', formData.name);
    setReviewRow('review-email', formData.email);
    setReviewRow('review-phone', formData.phone);
    setReviewRow('review-business', formData.businessName);
    document.getElementById('review-description').textContent = formData.description;
}

// Show success message inline
function showSuccessMessage(message) {
    const form = document.getElementById('customOrderForm');
    const successDiv = document.createElement('div');
    successDiv.id = 'success-message';
    successDiv.className = 'bg-emerald-500/20 border border-emerald-500/50 text-emerald-300 px-6 py-4 rounded-xl mb-6 flex items-center gap-3';
    successDiv.innerHTML = `<svg class="w-6 h-6 flex-shrink-0" fill="currentColor" viewBox="0 0 20 20"><path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.707-9.293a1 1 0 00-1.414-1.414L9 10.586 7.707 9.293a1 1 0 00-1.414 1.414l2 2a1 1 0 001.414 0l4-4z" clip-rule="evenodd"></path></svg><span>${message}</span>`;
    form.parentNode.insertBefore(successDiv, form);
    form.classList.add('hidden');
}

// Show form error message inline
function showFormError(message) {
    clearError('form-error');
    const submitBtn = document.getElementById('submitBtn');
    const errorDiv = document.createElement('div');
    errorDiv.id = 'error-form-error';
    errorDiv.className = 'error-message bg-red-500/20 border border-red-500/50 text-red-300 px-4 py-3 rounded-lg mb-4 flex items-center gap-2';
    errorDiv.innerHTML = `<svg class="w-5 h-5 flex-shrink-0" fill="currentColor" viewBox="0 0 20 20"><path fill-rule="evenodd" d="M18 10a8 8 0 11-16 0 8 8 0 0116 0zm-7 4a1 1 0 11-2 0 1 1 0 012 0zm-1-9a1 1 0 00-1 1v4a1 1 0 102 0V6a1 1 0 00-1-1z" clip-rule="evenodd"></path></svg><span>${message}</span>`;
    submitBtn.parentNode.insertBefore(errorDiv, submitBtn.parentNode.firstChild);
}

// Form submission
document.addEventListener('DOMContentLoaded', function() {
    // Load draft on page load
    loadDraft();

    const form = document.getElementById('customOrderForm');
    if (form) {
        // Clear errors on input change
        form.addEventListener('input', function(e) {
            if (e.target.id) {
                clearError(e.target.id);
            }
        });

        form.addEventListener('submit', async (e) => {
            e.preventDefault();

            // Clear previous errors
            clearAllErrors();

            // Collect all form data
            collectAllFormData();

            // Validate terms acceptance
            if (!formData.termsAccepted) {
                showError('terms', 'Please accept the Terms of Service to continue.');
                return;
            }

            // Build FormData for multipart submission (supports file uploads)
            const submitData = new FormData();

            // Append model file if provided
            if (formData.modelFile) {
                submitData.append('modelFile', formData.modelFile);
            }

            // Append reference images if provided
            const refImages = document.getElementById('reference-images');
            if (refImages && refImages.files.length > 0) {
                for (let i = 0; i < refImages.files.length; i++) {
                    submitData.append('referenceImages', refImages.files[i]);
                }
            }

            // Build JSON data object (excluding File objects)
            const jsonData = {
                projectType: formData.projectType || '',
                name: formData.name,
                email: formData.email,
                phone: formData.phone,
                businessName: formData.businessName,
                quantity: formData.quantity,
                material: formData.material || '',
                size: formData.size,
                color: formData.color,
                budget: formData.budget,
                neededBy: formData.neededBy,
                shipTo: formData.shipTo,
                services: formData.services ? formData.services.split(',') : [],
                description: formData.description,
                needDesign: formData.needDesign
            };
            submitData.append('data', JSON.stringify(jsonData));

            // Disable submit button while processing
            const submitBtn = document.getElementById('submitBtn');
            const originalText = submitBtn.textContent;
            submitBtn.disabled = true;
            submitBtn.textContent = 'Verifying...';

            try {
                // Get reCAPTCHA token
                const container = document.querySelector('[data-recaptcha-key]');
                const siteKey = container ? container.dataset.recaptchaKey : '';
                if (siteKey && typeof grecaptcha !== 'undefined') {
                    try {
                        const token = await grecaptcha.execute(siteKey, {action: 'custom_quote'});
                        submitData.append('g-recaptcha-response', token);
                    } catch (recaptchaError) {
                        console.error('reCAPTCHA error:', recaptchaError);
                        showFormError('Security verification failed. Please refresh the page and try again.');
                        return;
                    }
                }

                submitBtn.textContent = 'Submitting...';

                const response = await fetch('/custom/quote', {
                    method: 'POST',
                    body: submitData // No Content-Type header - browser sets multipart boundary
                });

                if (response.ok) {
                    // Clear the draft so refreshing starts fresh
                    if (draftId) {
                        try {
                            await fetch('/api/custom/draft', { method: 'DELETE' });
                        } catch (err) {
                            console.error('Error clearing draft:', err);
                        }
                    }
                    // Track generate_lead event with GA4
                    if (typeof Analytics !== 'undefined') {
                        Analytics.generateLead('custom_order', 150, {
                            project_type: formData.projectType || 'unknown',
                            has_model_file: !!formData.modelFile,
                            quantity: formData.quantity
                        });
                    }
                    // Track Lead event with Meta Pixel
                    if (typeof fbq !== 'undefined') {
                        fbq('track', 'Lead', {
                            content_name: 'Custom Quote Request',
                            content_category: formData.projectType || 'Custom Order'
                        });
                    }
                    // Show success message
                    showSuccessMessage('Thanks! Your quote request was sent. We\'ll email you a price and time frame, and check your inbox for a confirmation.');
                } else {
                    const errorData = await response.json().catch(() => ({}));
                    showFormError(errorData.error || 'There was an error submitting your request. Please try again.');
                }
            } catch (error) {
                console.error('Error:', error);
                showFormError('There was an error submitting your request. Please try again.');
            } finally {
                submitBtn.disabled = false;
                submitBtn.textContent = originalText;
            }
        });
    }
});
