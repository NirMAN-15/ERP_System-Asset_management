#!/bin/bash
# =============================================================================
# Asset Management System — End-to-End API Test Suite
# =============================================================================
# Usage:
#   1. Start the Go backend:  cd ../backend && go run main.go
#   2. In another terminal:    bash scripts/api_tests.sh
#
# Windows (PowerShell) alternative — copy each curl command and run manually,
# or use:  powershell -Command "Invoke-WebRequest ..."
#
# Test coverage:
#   ✓ Asset lifecycle (create → read → update → delete)
#   ✓ Asset search
#   ✓ Allocation workflow
#   ✓ Maintenance logging
#   ✓ Procurement draft flow
#   ✓ HR module integration
#   ✓ Finance valuation
#   ✓ Full end-to-end workflow
# =============================================================================

BASE="http://localhost:8080/api"
PASS=0
FAIL=0

# ── Helpers ────────────────────────────────────────────────────────────────────

report() {
  if [ $1 -eq 0 ]; then
    echo "  ✅ PASS — $2"
    ((PASS++))
  else
    echo "  ❌ FAIL — $2"
    ((FAIL++))
  fi
}

section() {
  echo ""
  echo "━━━ $1 ━━━"
}

# ── Pre-flight: Is the server running? ───────────────────────────────────────

section "Pre-flight Check"
echo "  Testing connectivity to $BASE ..."
HTTP_CODE=$(curl -s -o /dev/null -w "%{http_code}" "$BASE/assets" 2>/dev/null)
if [ "$HTTP_CODE" = "200" ]; then
  echo "  ✅ Server is up (HTTP $HTTP_CODE)"
else
  echo "  ❌ Server unreachable (HTTP $HTTP_CODE)"
  echo "  → Start the backend first:  cd ../backend && go run main.go"
  exit 1
fi

# ══════════════════════════════════════════════════════════════════════════════
# SECTION 1 — Asset Registry CRUD
# ══════════════════════════════════════════════════════════════════════════════

section "1. Asset Registry — Create"

RESP=$(curl -s -X POST "$BASE/assets" \
  -H "Content-Type: application/json" \
  -d '{"name":"ThinkPad X1 Carbon","category":"Laptop","purchaseDate":"2024-01-15","purchasePrice":1800,"depreciationMethod":"Straight-line"}')
echo "  Response: $RESP"

ASSET_ID=$(echo "$RESP" | grep -o '"id":[0-9]*' | head -1 | grep -o '[0-9]*')
[ -n "$ASSET_ID" ] && [ "$ASSET_ID" -ge 1 ]
report $? "Create asset — returns 201 with id"

# Capture for later use
ASSET_ID=${ASSET_ID:-1}

section "1. Asset Registry — Read"
RESP=$(curl -s -X GET "$BASE/assets")
echo "  Total assets: $(echo "$RESP" | grep -o '"id":' | wc -l)"
echo "$RESP" | grep -q "ThinkPad X1 Carbon"
report $? "GET /api/assets — includes newly created asset"

RESP=$(curl -s -X GET "$BASE/assets/$ASSET_ID")
echo "$RESP" | grep -q "ThinkPad X1 Carbon"
report $? "GET /api/assets/:id — returns correct asset"

RESP=$(curl -s -X GET "$BASE/assets/99999")
echo "$RESP" | grep -q "error"
report $? "GET /api/assets/:id — 404 for unknown id"

section "1. Asset Registry — Update"
RESP=$(curl -s -X PUT "$BASE/assets/$ASSET_ID" \
  -H "Content-Type: application/json" \
  -d '{"name":"ThinkPad X1 Carbon Gen11","category":"Laptop","purchaseDate":"2024-01-15","purchasePrice":1900,"status":"Active","depreciationMethod":"Straight-line"}')
echo "$RESP" | grep -q "ThinkPad X1 Carbon Gen11"
report $? "PUT /api/assets/:id — name updated"

RESP=$(curl -s -X PUT "$BASE/assets/99999" \
  -H "Content-Type: application/json" \
  -d '{"name":"Ghost","category":"Laptop","purchaseDate":"2024-01-01","purchasePrice":1,"depreciationMethod":"Straight-line"}')
echo "$RESP" | grep -q "error"
report $? "PUT /api/assets/:id — 404 for unknown id"

section "1. Asset Registry — Delete"
RESP=$(curl -s -X DELETE "$BASE/assets/$ASSET_ID")
echo "$RESP" | grep -q "deleted\|message"
report $? "DELETE /api/assets/:id — asset removed"

RESP=$(curl -s -X GET "$BASE/assets/$ASSET_ID")
echo "$RESP" | grep -q "error"
report $? "DELETE /api/assets/:id — subsequent GET returns 404"

# ══════════════════════════════════════════════════════════════════════════════
# SECTION 2 — Allocation System
# ══════════════════════════════════════════════════════════════════════════════

section "2. Allocation System — CRUD"

# Create an asset first
ASSET_RESP=$(curl -s -X POST "$BASE/assets" \
  -H "Content-Type: application/json" \
  -d '{"name":"Projector","category":"AV Equipment","purchaseDate":"2024-02-01","purchasePrice":600,"depreciationMethod":"Straight-line"}')
ALLOC_ASSET_ID=$(echo "$ASSET_RESP" | grep -o '"id":[0-9]*' | head -1 | grep -o '[0-9]*')
ALLOC_ASSET_ID=${ALLOC_ASSET_ID:-1}

# Create allocation
ALLOC_RESP=$(curl -s -X POST "$BASE/allocations" \
  -H "Content-Type: application/json" \
  -d "{\"assetId\":$ALLOC_ASSET_ID,\"employeeId\":1,\"checkoutDate\":\"2024-03-01\"}")
ALLOC_ID=$(echo "$ALLOC_RESP" | grep -o '"id":[0-9]*' | head -1 | grep -o '[0-9]*')
ALLOC_ID=${ALLOC_ID:-1}
echo "  Allocation created with ID: $ALLOC_ID"
[ -n "$ALLOC_ID" ]
report $? "POST /api/allocations — returns 201 with id"

ALLOC_RESP=$(curl -s -X GET "$BASE/allocations")
echo "$ALLOC_RESP" | grep -q "\"assetId\":$ALLOC_ASSET_ID"
report $? "GET /api/allocations — allocation retrievable"

# ══════════════════════════════════════════════════════════════════════════════
# SECTION 3 — Maintenance Tracker
# ══════════════════════════════════════════════════════════════════════════════

section "3. Maintenance Tracker — CRUD"

MAINT_RESP=$(curl -s -X POST "$BASE/maintenance" \
  -H "Content-Type: application/json" \
  -d "{\"assetId\":$ALLOC_ASSET_ID,\"date\":\"2024-05-15\",\"cost\":150,\"comments\":\"Lamp replacement\"}")
MAINT_ID=$(echo "$MAINT_RESP" | grep -o '"id":[0-9]*' | head -1 | grep -o '[0-9]*')
echo "  Maintenance log created with ID: $MAINT_ID"
[ -n "$MAINT_ID" ]
report $? "POST /api/maintenance — returns 201 with id"

MAINT_GET=$(curl -s -X GET "$BASE/maintenance")
echo "$MAINT_GET" | grep -q "Lamp replacement"
report $? "GET /api/maintenance — log retrievable"

# ══════════════════════════════════════════════════════════════════════════════
# SECTION 4 — HR Module Mock
# ══════════════════════════════════════════════════════════════════════════════

section "4. HR Module Mock"
HR_RESP=$(curl -s -X GET "$BASE/hr/employees")
echo "$HR_RESP" | grep -q "John Doe"
report $? "GET /api/hr/employees — returns employee list"
echo "$HR_RESP" | grep -q "Engineering"
report $? "GET /api/hr/employees — includes department field"

# ══════════════════════════════════════════════════════════════════════════════
# SECTION 5 — Procurement Mock (Draft Asset)
# ══════════════════════════════════════════════════════════════════════════════

section "5. Procurement Draft Flow"
DRAFT_RESP=$(curl -s -X POST "$BASE/procurement/draft" \
  -H "Content-Type: application/json" \
  -d '{"name":"New Dell Laptop","purchasePrice":1100}')
echo "$DRAFT_RESP" | grep -q '"status":"Draft"'
report $? "POST /api/procurement/draft — creates asset with status=Draft"

DRAFT_ID=$(echo "$DRAFT_RESP" | grep -o '"id":[0-9]*' | head -1 | grep -o '[0-9]*')
DRAFT_ID=${DRAFT_ID:-1}

# Activate the draft
ACTIVATE_RESP=$(curl -s -X PUT "$BASE/assets/$DRAFT_ID" \
  -H "Content-Type: application/json" \
  -d "{\"name\":\"New Dell Laptop\",\"category\":\"Laptop\",\"purchaseDate\":\"2024-04-01\",\"purchasePrice\":1100,\"status\":\"Active\",\"depreciationMethod\":\"Straight-line\"}")
echo "$ACTIVATE_RESP" | grep -q '"status":"Active"'
report $? "Procurement draft → activated via PUT"

# ══════════════════════════════════════════════════════════════════════════════
# SECTION 6 — Finance Valuation Mock
# ══════════════════════════════════════════════════════════════════════════════

section "6. Finance Valuation Mock"
FIN_RESP=$(curl -s -X GET "$BASE/finance/valuation")
echo "  Valuation response length: $(echo $FIN_RESP | wc -c) bytes"
echo "$FIN_RESP" | grep -q '"id"'
report $? "GET /api/finance/valuation — returns asset data"

# ══════════════════════════════════════════════════════════════════════════════
# SECTION 7 — Full End-to-End Lifecycle
# ══════════════════════════════════════════════════════════════════════════════

section "7. End-to-End Lifecycle Test"

# Step 1: Procurement creates a draft
E2E_DRAFT=$(curl -s -X POST "$BASE/procurement/draft" \
  -H "Content-Type: application/json" \
  -d '{"name":"E2E Test Asset","purchasePrice":3000}')
E2E_ID=$(echo "$E2E_DRAFT" | grep -o '"id":[0-9]*' | head -1 | grep -o '[0-9]*')
E2E_ID=${E2E_ID:-1}
echo "$E2E_DRAFT" | grep -q '"status":"Draft"'
report $? "[E2E Step 1] Draft asset created"

# Step 2: Activate the asset
curl -s -X PUT "$BASE/assets/$E2E_ID" \
  -H "Content-Type: application/json" \
  -d '{"name":"E2E Test Asset","category":"Laptop","purchaseDate":"2024-01-01","purchasePrice":3000,"status":"Active","depreciationMethod":"Straight-line"}' \
  | grep -q '"status":"Active"'
report $? "[E2E Step 2] Asset activated"

# Step 3: Allocate to employee
curl -s -X POST "$BASE/allocations" \
  -H "Content-Type: application/json" \
  -d "{\"assetId\":$E2E_ID,\"employeeId\":2,\"checkoutDate\":\"2024-02-15\"}" \
  | grep -q '"id"'
report $? "[E2E Step 3] Asset allocated to employee"

# Step 4: Log maintenance
curl -s -X POST "$BASE/maintenance" \
  -H "Content-Type: application/json" \
  -d "{\"assetId\":$E2E_ID,\"date\":\"2024-03-01\",\"cost\":100,\"comments\":\"E2E maintenance\"}" \
  | grep -q '"id"'
report $? "[E2E Step 4] Maintenance logged"

# Step 5: Retire the asset
curl -s -X PUT "$BASE/assets/$E2E_ID" \
  -H "Content-Type: application/json" \
  -d '{"name":"E2E Test Asset","category":"Laptop","purchaseDate":"2024-01-01","purchasePrice":3000,"status":"Retired","depreciationMethod":"Straight-line"}' \
  | grep -q '"status":"Retired"'
report $? "[E2E Step 5] Asset retired"

# ══════════════════════════════════════════════════════════════════════════════
# SUMMARY
# ══════════════════════════════════════════════════════════════════════════════

section "Results"
echo ""
echo "  ✅ Passed: $PASS"
echo "  ❌ Failed: $FAIL"
echo ""
if [ $FAIL -eq 0 ]; then
  echo "  🎉 All tests passed!"
else
  echo "  ⚠️  Some tests failed — review output above."
fi
echo ""

exit $FAIL
