// Cart rendering functionality for cart page
document.addEventListener('DOMContentLoaded', function() {
    async function fetchAndRenderCart() {
        try {
            const response = await fetch('/api/cart');
            if (!response.ok) {
                throw new Error('Failed to fetch cart');
            }
            const cart = await response.json();
            renderCart(cart);

            // Track view_cart event with GA4
            if (typeof Analytics !== 'undefined' && cart.items && cart.items.length > 0) {
                const cartTotal = cart.totalCents ? cart.totalCents / 100 : 0;
                Analytics.viewCart({
                    total: cartTotal,
                    items: cart.items.map(item => ({
                        id: item.product_id,
                        name: item.name,
                        category: '',
                        price: item.price_cents / 100,
                        quantity: item.quantity
                    }))
                });
            }

            // Load saved shipping selection after cart renders
            if (cart.items && cart.items.length > 0 && window.shippingManager) {
                await window.shippingManager.loadSavedShipping();
            }
        } catch (error) {
            console.error('Error fetching cart:', error);
            renderCart({ items: [] });
        }
    }

    function renderCart(cart) {
        const items = cart.items || [];
        const emptyCart = document.getElementById('empty-cart');
        const cartItemsSection = document.getElementById('cart-items-section');
        const cartItems = document.getElementById('cart-items');
        const cartSummary = document.getElementById('cart-summary');
        const cartShipping = document.getElementById('cart-shipping');
        const cartTotal = document.getElementById('cart-total');
        const cartSubtotal = document.getElementById('cart-subtotal');
        const checkoutSteps = document.getElementById('checkout-steps');

        if (items.length === 0) {
            emptyCart.classList.remove('hidden');
            if (cartItemsSection) cartItemsSection.classList.add('hidden');
            cartSummary.classList.add('hidden');
            cartShipping.classList.add('hidden');
            if (checkoutSteps) checkoutSteps.classList.add('hidden');
            return;
        }

        emptyCart.classList.add('hidden');
        if (cartItemsSection) cartItemsSection.classList.remove('hidden');
        cartSummary.classList.remove('hidden');
        cartShipping.classList.remove('hidden');
        if (checkoutSteps) checkoutSteps.classList.remove('hidden');

        // Initialize checkout button in disabled state
        initializeCheckoutButton();

        // Render cart items using string concatenation
        cartItems.innerHTML = items.map(item => {
            // Fix image URL - check if it already has the full path
            let imageSrc = '';
            if (item.image_url) {
                if (item.image_url.startsWith('/public/')) {
                    imageSrc = item.image_url;
                } else if (item.image_url.startsWith('/images/')) {
                    imageSrc = '/public' + item.image_url;
                } else {
                    imageSrc = '/public/images/products/' + item.image_url;
                }
            }

            const imageHtml = '<div class="bp-photo w-24 h-24">' +
                (imageSrc ? '<img src="' + imageSrc + '" alt="' + item.name + '">' : '') + '</div>';
            const variantLabel = item.variant_name || '';
            const variantSku = item.variant_sku || '';
            const variantLine = variantLabel ? `<p class="text-sm bp-muted">${variantLabel}${variantSku ? ` · ${variantSku}` : ''}</p>` : '';

            // Shipping time based on stock quantity
            const shippingConfig = cart.shippingConfig || { inStockMessage: 'Ships in 1-3 days', outOfStockMessage: 'Ships in 4-5 days' };
            const stockQuantity = item.stock_quantity || 0;
            const shippingTimeText = stockQuantity > 0 ? shippingConfig.inStockMessage : shippingConfig.outOfStockMessage;
            const qtyButton = (label, sign, quantity) =>
                '<button type="button" class="cart-update-btn bp-step-btn" aria-label="' + label + '" data-cart-item-id="' + item.id + '" data-quantity="' + quantity + '">' + sign + '</button>';

            return '<div class="flex gap-5 border-t bp-border-color py-6">' +
                '<div class="shrink-0">' + imageHtml + '</div>' +
                '<div class="min-w-0 flex-1">' +
                    '<div class="flex justify-between gap-4">' +
                        '<h3 class="font-semibold">' + item.name + '</h3>' +
                        '<p>$' + (item.price_cents / 100).toFixed(2) + '</p>' +
                    '</div>' +
                    variantLine +
                    '<p class="text-sm bp-muted">' + shippingTimeText + '</p>' +
                    '<div class="mt-4 flex items-center justify-between gap-4">' +
                        '<div class="flex items-center gap-3">' +
                            qtyButton('Remove one', '−', item.quantity - 1) +
                            '<span class="min-w-6 text-center">' + item.quantity + '</span>' +
                            qtyButton('Add one', '+', item.quantity + 1) +
                        '</div>' +
                        '<button type="button" class="cart-remove-btn bp-link text-sm" data-cart-item-id="' + item.id + '">Remove</button>' +
                    '</div>' +
                '</div>' +
            '</div>';
        }).join('');

        // Update subtotal and total - API returns totalCents (camelCase), not total_cents (snake_case)
        const subtotal = cart.totalCents || 0;
        cartSubtotal.textContent = '$' + (subtotal / 100).toFixed(2);
        cartTotal.textContent = '$' + (subtotal / 100).toFixed(2); // Initial total = subtotal

        // Initialize shipping options
        if (window.shippingManager) {
            window.shippingManager.updateShippingUI('address-required');
        }
    }

    // Initialize checkout button in disabled state
    function initializeCheckoutButton() {
        const checkoutBtn = document.getElementById('proceed-checkout-btn');
        const checkoutBtnText = document.getElementById('checkout-btn-text');

        if (checkoutBtn) {
            checkoutBtn.disabled = true;

            if (checkoutBtnText) {
                checkoutBtnText.textContent = 'Select Shipping to Continue';
            }
        }
    }

    // Make initializeCheckoutButton globally available
    window.initializeCheckoutButton = initializeCheckoutButton;

    // Initial render
    fetchAndRenderCart();

    // Make fetchAndRenderCart globally available for cart updates
    window.refreshCart = fetchAndRenderCart;
});
