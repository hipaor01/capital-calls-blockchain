// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

import {Test} from "forge-std/Test.sol";
import {IERC20} from "@openzeppelin/contracts/token/ERC20/IERC20.sol";
import {MockUSD} from "../src/MockUSD.sol";
import {CapitalCalls} from "../src/CapitalCalls.sol";

/// @dev Owner of the fund and the token. Turns fuzzed inputs into valid actions, so that every run
///      exercises real sequences of calls, payments, withdrawals and direct transfers.
contract CapitalCallsHandler is Test {
    MockUSD public immutable token;
    CapitalCalls public immutable fund;
    uint256 public directTransfers;

    constructor(address treasury, address[] memory investors) {
        token = new MockUSD(address(this));
        fund = new CapitalCalls(address(this), IERC20(address(token)), treasury);
        for (uint256 i = 0; i < investors.length; i++) {
            // Odd amounts, so that rounding is exercised.
            fund.setCommitment(investors[i], 100_000_000_003 * (i + 1));
        }
    }

    function openCall(uint256 bps) external {
        uint256 remainingBps = fund.BPS_DENOMINATOR() - fund.calledBps();
        if (remainingBps == 0) return;
        // Capped per call so that a run can open several of them.
        uint256 maxBps = remainingBps < 2_500 ? remainingBps : 2_500;
        fund.openCall(bound(bps, 1, maxBps), uint64(block.timestamp + 7 days));
    }

    function pay(uint256 callSeed, uint256 investorSeed, uint256 amount) external {
        uint256 calls = fund.callCount();
        if (calls == 0) return;
        uint256 callId = callSeed % calls;
        address investor = fund.investorAt(investorSeed % fund.investorCount());
        uint256 remaining = fund.outstanding(callId, investor);
        if (remaining == 0) return;
        amount = bound(amount, 1, remaining);

        token.mint(investor, amount);
        vm.startPrank(investor);
        token.approve(address(fund), amount);
        fund.pay(callId, amount);
        vm.stopPrank();
    }

    function withdraw(uint256 amount) external {
        uint256 available = fund.withdrawable();
        if (available == 0) return;
        fund.withdraw(bound(amount, 1, available));
    }

    function transferDirectly(uint256 amount) external {
        amount = bound(amount, 1, 1_000_000_000);
        token.mint(address(fund), amount);
        directTransfers += amount;
    }
}

contract CapitalCallsInvariantTest is Test {
    address private treasury = makeAddr("treasury");

    CapitalCallsHandler private handler;
    MockUSD private token;
    CapitalCalls private fund;

    function setUp() public {
        address[] memory investors = new address[](2);
        investors[0] = makeAddr("alice");
        investors[1] = makeAddr("bob");

        handler = new CapitalCallsHandler(treasury, investors);
        token = handler.token();
        fund = handler.fund();
        targetContract(address(handler));
    }

    /// @dev Stronger than `balance >= totalPaid - totalWithdrawn`: any difference is exactly the direct transfers.
    function invariant_BalanceMatchesAccounting() public view {
        assertEq(
            token.balanceOf(address(fund)), fund.totalPaid() - fund.totalWithdrawn() + handler.directTransfers()
        );
    }

    function invariant_TreasuryReceivesExactlyWhatIsWithdrawn() public view {
        assertEq(token.balanceOf(treasury), fund.totalWithdrawn());
    }

    function invariant_PaidNeverExceedsCalledNorCommitted() public view {
        uint256 called;
        for (uint256 i = 0; i < fund.investorCount(); i++) {
            called += fund.totalCalledFor(fund.investorAt(i));
        }
        assertLe(fund.totalPaid(), called);
        assertLe(called, fund.totalCommitted());
    }
}
