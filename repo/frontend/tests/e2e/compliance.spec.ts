import { test, expect } from '@playwright/test';

test.describe('Compliance Management', () => {
  test.beforeEach(async ({ page }) => {
    // Login as admin user
    await page.goto('/login');
    await page.fill('[data-testid="email"]', 'admin@test.com');
    await page.fill('[data-testid="password"]', 'password123');
    await page.click('[data-testid="login-button"]');
    await expect(page.locator('[data-testid="dashboard"]')).toBeVisible();
  });

  test('should create a new client', async ({ page }) => {
    await page.click('[data-testid="compliance-menu"]');
    await page.click('[data-testid="clients-menu"]');
    await expect(page.locator('h1')).toContainText('Clients');
    
    // Click add client button
    await page.click('[data-testid="add-client-button"]');
    await expect(page.locator('[data-testid="client-form"]')).toBeVisible();
    
    // Fill client form
    await page.fill('[data-testid="client-name"]', 'Test Client Company');
    await page.fill('[data-testid="client-code"]', 'TC001');
    await page.fill('[data-testid="contact-person"]', 'John Doe');
    await page.fill('[data-testid="contact-phone"]', '+1234567890');
    await page.fill('[data-testid="contact-email"]', 'john@testclient.com');
    await page.fill('[data-testid="address"]', '123 Test Street, Test City');
    
    // Submit form
    await page.click('[data-testid="save-client-button"]');
    
    // Verify client was created
    await expect(page.locator('[data-testid="success-message"]')).toContainText('Client created successfully');
    await expect(page.locator('[data-testid="client-list"]')).toContainText('Test Client Company');
  });

  test('should create a new supplier', async ({ page }) => {
    await page.click('[data-testid="compliance-menu"]');
    await page.click('[data-testid="suppliers-menu"]');
    await expect(page.locator('h1')).toContainText('Suppliers');
    
    // Click add supplier button
    await page.click('[data-testid="add-supplier-button"]');
    await expect(page.locator('[data-testid="supplier-form"]')).toBeVisible();
    
    // Fill supplier form
    await page.fill('[data-testid="supplier-name"]', 'Test Supplier Ltd');
    await page.fill('[data-testid="supplier-code"]', 'TS001');
    await page.fill('[data-testid="license-number"]', 'LIC123456');
    await page.fill('[data-testid="contact-person"]', 'Jane Smith');
    await page.fill('[data-testid="contact-phone"]', '+0987654321');
    await page.fill('[data-testid="contact-email"]', 'jane@testsupplier.com');
    
    // Submit form
    await page.click('[data-testid="save-supplier-button"]');
    
    // Verify supplier was created
    await expect(page.locator('[data-testid="success-message"]')).toContainText('Supplier created successfully');
    await expect(page.locator('[data-testid="supplier-list"]')).toContainText('Test Supplier Ltd');
  });

  test('should create qualification profile for client', async ({ page }) => {
    // First create a client
    await page.click('[data-testid="compliance-menu"]');
    await page.click('[data-testid="clients-menu"]');
    await page.click('[data-testid="add-client-button"]');
    await page.fill('[data-testid="client-name"]', 'Qualified Client');
    await page.fill('[data-testid="client-code"]', 'QC001');
    await page.click('[data-testid="save-client-button"]');
    await expect(page.locator('[data-testid="success-message"]')).toBeVisible();
    
    // Navigate to client details
    await page.click('[data-testid="client-list"] >> text=Qualified Client');
    await expect(page.locator('[data-testid="client-details"]')).toBeVisible();
    
    // Add qualification
    await page.click('[data-testid="add-qualification-button"]');
    await expect(page.locator('[data-testid="qualification-form"]')).toBeVisible();
    
    // Fill qualification form
    await page.selectOption('[data-testid="qualification-type"]', 'Business License');
    await page.fill('[data-testid="qualification-number"]', 'BL789012');
    await page.fill('[data-testid="issuing-authority"]', 'State Business Authority');
    
    // Set dates
    const issuedDate = new Date();
    issuedDate.setFullYear(issuedDate.getFullYear() - 1);
    const expiryDate = new Date();
    expiryDate.setFullYear(expiryDate.getFullYear() + 2);
    
    await page.fill('[data-testid="issued-date"]', issuedDate.toISOString().split('T')[0]);
    await page.fill('[data-testid="expiry-date"]', expiryDate.toISOString().split('T')[0]);
    await page.fill('[data-testid="notes"]', 'Valid business license for operations');
    
    // Submit form
    await page.click('[data-testid="save-qualification-button"]');
    
    // Verify qualification was created
    await expect(page.locator('[data-testid="success-message"]')).toContainText('Qualification added successfully');
    await expect(page.locator('[data-testid="qualification-list"]')).toContainText('Business License');
  });

  test('should create medication restriction', async ({ page }) => {
    await page.click('[data-testid="compliance-menu"]');
    await page.click('[data-testid="medications-menu"]');
    await expect(page.locator('h1')).toContainText('Medication Restrictions');
    
    // Click add restriction button
    await page.click('[data-testid="add-restriction-button"]');
    await expect(page.locator('[data-testid="restriction-form"]')).toBeVisible();
    
    // Fill restriction form
    await page.fill('[data-testid="medication-name"]', 'Test Medication');
    await page.fill('[data-testid="medication-code"]', 'TM001');
    await page.selectOption('[data-testid="restriction-type"]', 'prescription_required');
    await page.fill('[data-testid="max-quantity"]', '30');
    await page.fill('[data-testid="max-days-supply"]', '90');
    await page.fill('[data-testid="description"]', 'Test medication requiring prescription');
    
    // Submit form
    await page.click('[data-testid="save-restriction-button"]');
    
    // Verify restriction was created
    await expect(page.locator('[data-testid="success-message"]')).toContainText('Restriction created successfully');
    await expect(page.locator('[data-testid="restriction-list"]')).toContainText('Test Medication');
  });

  test('should create prescription record', async ({ page }) => {
    // Create client and supplier first
    await createTestClient(page, 'Prescription Client', 'PC001');
    await createTestSupplier(page, 'Prescription Supplier', 'PS001');
    
    // Navigate to prescriptions
    await page.click('[data-testid="compliance-menu"]');
    await page.click('[data-testid="prescriptions-menu"]');
    await expect(page.locator('h1')).toContainText('Prescriptions');
    
    // Click add prescription button
    await page.click('[data-testid="add-prescription-button"]');
    await expect(page.locator('[data-testid="prescription-form"]')).toBeVisible();
    
    // Fill prescription form
    await page.selectOption('[data-testid="client-select"]', 'Prescription Client');
    await page.selectOption('[data-testid="supplier-select"]', 'Prescription Supplier');
    await page.fill('[data-testid="medication-name"]', 'Test Medication');
    await page.fill('[data-testid="quantity"]', '10');
    await page.fill('[data-testid="days-supply"]', '30');
    await page.fill('[data-testid="prescriber-name"]', 'Dr. Test Doctor');
    await page.fill('[data-testid="prescriber-license"]', 'DOC123456');
    
    // Set prescription date
    const prescriptionDate = new Date().toISOString().split('T')[0];
    await page.fill('[data-testid="prescription-date"]', prescriptionDate);
    
    // Submit form
    await page.click('[data-testid="save-prescription-button"]');
    
    // Verify prescription was created
    await expect(page.locator('[data-testid="success-message"]')).toContainText('Prescription created successfully');
    await expect(page.locator('[data-testid="prescription-list"]')).toContainText('Test Medication');
  });

  test('should check medication restrictions', async ({ page }) => {
    // Create a medication restriction first
    await page.click('[data-testid="compliance-menu"]');
    await page.click('[data-testid="medications-menu"]');
    await page.click('[data-testid="add-restriction-button"]');
    await page.fill('[data-testid="medication-name"]', 'Restricted Medication');
    await page.selectOption('[data-testid="restriction-type"]', 'prescription_required');
    await page.fill('[data-testid="max-quantity"]', '20');
    await page.click('[data-testid="save-restriction-button"]');
    await expect(page.locator('[data-testid="success-message"]')).toBeVisible();
    
    // Navigate to restriction check
    await page.click('[data-testid="check-restriction-menu"]');
    await expect(page.locator('[data-testid="restriction-check-form"]')).toBeVisible();
    
    // Test allowed quantity
    await page.fill('[data-testid="medication-name"]', 'Restricted Medication');
    await page.fill('[data-testid="quantity"]', '15');
    await page.click('[data-testid="check-restriction-button"]');
    
    // Should show allowed
    await expect(page.locator('[data-testid="restriction-result"]')).toContainText('Allowed');
    await expect(page.locator('[data-testid="restriction-details"]')).toContainText('Maximum quantity: 20');
    
    // Test exceeding quantity
    await page.fill('[data-testid="quantity"]', '25');
    await page.click('[data-testid="check-restriction-button"]');
    
    // Should show not allowed
    await expect(page.locator('[data-testid="restriction-result"]')).toContainText('Not Allowed');
    await expect(page.locator('[data-testid="restriction-reason"]')).toContainText('Maximum quantity');
  });

  test('should view expiry dashboard', async ({ page }) => {
    // Create a client with expiring qualification
    await createTestClient(page, 'Expiry Client', 'EC001');
    
    await page.click('[data-testid="client-list"] >> text=Expiry Client');
    await page.click('[data-testid="add-qualification-button"]');
    await page.selectOption('[data-testid="qualification-type"]', 'Business License');
    await page.fill('[data-testid="qualification-number"]', 'BL123456');
    
    // Set expiry date to 15 days from now
    const expiryDate = new Date();
    expiryDate.setDate(expiryDate.getDate() + 15);
    await page.fill('[data-testid="expiry-date"]', expiryDate.toISOString().split('T')[0]);
    await page.click('[data-testid="save-qualification-button"]');
    
    // Navigate to expiry dashboard
    await page.click('[data-testid="compliance-menu"]');
    await page.click('[data-testid="expiry-dashboard-menu"]');
    await expect(page.locator('h1')).toContainText('Expiry Dashboard');
    
    // Verify expiring soon section
    await expect(page.locator('[data-testid="expiring-soon-section"]')).toBeVisible();
    await expect(page.locator('[data-testid="expiring-soon-list"]')).toContainText('Business License');
  });

  test('should search purchase ledger', async ({ page }) => {
    // Create a purchase entry first
    await createTestClient(page, 'Ledger Client', 'LC001');
    await createTestSupplier(page, 'Ledger Supplier', 'LS001');
    
    await page.click('[data-testid="compliance-menu"]');
    await page.click('[data-testid="prescriptions-menu"]');
    await page.click('[data-testid="add-prescription-button"]');
    await page.selectOption('[data-testid="client-select"]', 'Ledger Client');
    await page.selectOption('[data-testid="supplier-select"]', 'Ledger Supplier');
    await page.fill('[data-testid="medication-name"]', 'Ledger Medication');
    await page.fill('[data-testid="quantity"]', '20');
    await page.fill('[data-testid="prescription-date"]', new Date().toISOString().split('T')[0]);
    await page.click('[data-testid="save-prescription-button"]');
    
    // Navigate to purchase ledger
    await page.click('[data-testid="compliance-menu"]');
    await page.click('[data-testid="purchase-ledger-menu"]');
    await expect(page.locator('h1')).toContainText('Purchase Ledger');
    
    // Search by client
    await page.selectOption('[data-testid="client-filter"]', 'Ledger Client');
    await page.click('[data-testid="search-button"]');
    
    // Verify search results
    await expect(page.locator('[data-testid="ledger-list"]')).toContainText('Ledger Medication');
    
    // Search by medication
    await page.selectOption('[data-testid="client-filter"]', 'All Clients');
    await page.fill('[data-testid="medication-filter"]', 'Ledger Medication');
    await page.click('[data-testid="search-button"]');
    
    // Verify search results
    await expect(page.locator('[data-testid="ledger-list"]')).toContainText('Ledger Medication');
  });
});

// Helper functions
async function createTestClient(page: any, name: string, code: string) {
  await page.click('[data-testid="compliance-menu"]');
  await page.click('[data-testid="clients-menu"]');
  await page.click('[data-testid="add-client-button"]');
  await page.fill('[data-testid="client-name"]', name);
  await page.fill('[data-testid="client-code"]', code);
  await page.click('[data-testid="save-client-button"]');
  await expect(page.locator('[data-testid="success-message"]')).toBeVisible();
}

async function createTestSupplier(page: any, name: string, code: string) {
  await page.click('[data-testid="compliance-menu"]');
  await page.click('[data-testid="suppliers-menu"]');
  await page.click('[data-testid="add-supplier-button"]');
  await page.fill('[data-testid="supplier-name"]', name);
  await page.fill('[data-testid="supplier-code"]', code);
  await page.click('[data-testid="save-supplier-button"]');
  await expect(page.locator('[data-testid="success-message"]')).toBeVisible();
}
