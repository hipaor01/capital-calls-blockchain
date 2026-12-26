// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

import {Test} from "forge-std/Test.sol";
import {Ownable} from "@openzeppelin/contracts/access/Ownable.sol";
import {IERC20} from "@openzeppelin/contracts/token/ERC20/IERC20.sol";
import {IERC20Errors} from "@openzeppelin/contracts/interfaces/draft-IERC6093.sol";
import {MockUSD} from "../src/MockUSD.sol";
import {CapitalCalls} from "../src/CapitalCalls.sol";

contract CapitalCallsTest is Test {
    uint256 private constant UNIT = 1_000_000; // 1 MockUSD in base units

    address private manager = makeAddr("manager");
    address private treasury = makeAddr("treasury");
    address private alice = makeAddr("alice");
    address private bob = makeAddr("bob");
    address private outsider = makeAddr("outsider");

    MockUSD private token;
    CapitalCalls private fund;

    function setUp() public {
        token = new MockUSD(manager);
        fund = new CapitalCalls(manager, IERC20(address(token)), treasury);
    }

    function _registerTwoInvestors() private {
        vm.startPrank(manager);
        fund.setCommitment(alice, 100_000 * UNIT);
        fund.setCommitment(bob, 50_000 * UNIT);
        vm.stopPrank();
    }

    /// @dev Mints `amount` MockUSD to `investor` and approves the fund to pull it.
    function _fundAndApprove(address investor, uint256 amount) private {
        vm.prank(manager);
        token.mint(investor, amount);
        vm.prank(investor);
        token.approve(address(fund), amount);
    }

    function _pay(address investor, uint256 callId, uint256 amount) private {
        vm.prank(investor);
        fund.pay(callId, amount);
    }

    function _openCall(uint256 bps) private returns (uint256) {
        vm.prank(manager);
        return fund.openCall(bps, uint64(block.timestamp + 7 days));
    }

    // ---------------------------------------------------------------------
    // Deployment
    // ---------------------------------------------------------------------

    function test_Constructor_SetsImmutables() public view {
        assertEq(fund.owner(), manager);
        assertEq(address(fund.paymentToken()), address(token));
        assertEq(fund.treasury(), treasury);
    }

    function test_Constructor_RevertsOnZeroTreasury() public {
        vm.expectRevert(CapitalCalls.ZeroAddress.selector);
        new CapitalCalls(manager, IERC20(address(token)), address(0));
    }

    // ---------------------------------------------------------------------
    // Commitments
    // ---------------------------------------------------------------------

    function test_SetCommitment_RegistersInvestorsAndEmits() public {
        vm.expectEmit(true, false, false, true, address(fund));
        emit CapitalCalls.CommitmentSet(alice, 100_000 * UNIT);
        _registerTwoInvestors();

        assertEq(fund.investorCount(), 2);
        assertEq(fund.investorAt(0), alice);
        assertEq(fund.investorAt(1), bob);
        assertEq(fund.commitmentOf(alice), 100_000 * UNIT);
        assertEq(fund.totalCommitted(), 150_000 * UNIT);
        assertTrue(fund.isInvestor(bob));
        assertFalse(fund.isInvestor(outsider));
    }

    function test_SetCommitment_CorrectionBeforeFirstCallDoesNotDuplicate() public {
        _registerTwoInvestors();
        vm.prank(manager);
        fund.setCommitment(alice, 80_000 * UNIT);

        assertEq(fund.investorCount(), 2);
        assertEq(fund.commitmentOf(alice), 80_000 * UNIT);
        assertEq(fund.totalCommitted(), 130_000 * UNIT);
    }

    function test_SetCommitment_RevertsForNonOwner() public {
        vm.prank(outsider);
        vm.expectRevert(abi.encodeWithSelector(Ownable.OwnableUnauthorizedAccount.selector, outsider));
        fund.setCommitment(alice, UNIT);
    }

    function test_SetCommitment_RevertsOnZeroAddressOrAmount() public {
        vm.startPrank(manager);
        vm.expectRevert(CapitalCalls.ZeroAddress.selector);
        fund.setCommitment(address(0), UNIT);
        vm.expectRevert(CapitalCalls.ZeroAmount.selector);
        fund.setCommitment(alice, 0);
        vm.stopPrank();
    }

    function test_SetCommitment_FrozenAfterFirstCall() public {
        _registerTwoInvestors();
        _openCall(2_000);

        vm.startPrank(manager);
        vm.expectRevert(CapitalCalls.CommitmentsFrozen.selector);
        fund.setCommitment(alice, 1);
        vm.expectRevert(CapitalCalls.CommitmentsFrozen.selector);
        fund.setCommitment(outsider, UNIT);
        vm.stopPrank();
    }

    // ---------------------------------------------------------------------
    // Calls
    // ---------------------------------------------------------------------

    function test_OpenCall_TwentyPercentDueAmounts() public {
        _registerTwoInvestors();
        uint64 deadline = uint64(block.timestamp + 7 days);

        vm.expectEmit(true, false, false, true, address(fund));
        emit CapitalCalls.CallOpened(0, 2_000, 2_000, deadline);
        vm.prank(manager);
        uint256 callId = fund.openCall(2_000, deadline);

        assertEq(callId, 0);
        assertEq(fund.callCount(), 1);
        assertEq(fund.calledBps(), 2_000);
        assertEq(fund.amountDue(callId, alice), 20_000 * UNIT);
        assertEq(fund.amountDue(callId, bob), 10_000 * UNIT);
        assertEq(fund.amountDue(callId, outsider), 0);
        assertEq(fund.getCall(callId).deadline, deadline);
    }

    function test_OpenCall_SuccessiveCallsUseOriginalCommitment() public {
        _registerTwoInvestors();
        uint256 first = _openCall(2_000);
        uint256 second = _openCall(3_000);

        assertEq(fund.amountDue(first, alice), 20_000 * UNIT);
        assertEq(fund.amountDue(second, alice), 30_000 * UNIT);
        assertEq(fund.totalCalledFor(alice), 50_000 * UNIT);
    }

    function test_OpenCall_RevertsForNonOwner() public {
        _registerTwoInvestors();
        vm.prank(outsider);
        vm.expectRevert(abi.encodeWithSelector(Ownable.OwnableUnauthorizedAccount.selector, outsider));
        fund.openCall(2_000, uint64(block.timestamp + 1 days));
    }

    function test_OpenCall_RevertsWhenExceedingCommitments() public {
        _registerTwoInvestors();
        _openCall(8_000);

        vm.prank(manager);
        vm.expectRevert(abi.encodeWithSelector(CapitalCalls.CallExceedsCommitments.selector, 8_000, 2_001));
        fund.openCall(2_001, uint64(block.timestamp + 1 days));
    }

    function test_OpenCall_RevertsWithoutInvestors() public {
        vm.prank(manager);
        vm.expectRevert(CapitalCalls.NoInvestors.selector);
        fund.openCall(2_000, uint64(block.timestamp + 1 days));
    }

    function test_OpenCall_RevertsOnZeroBpsOrPastDeadline() public {
        _registerTwoInvestors();
        vm.startPrank(manager);
        vm.expectRevert(CapitalCalls.ZeroBps.selector);
        fund.openCall(0, uint64(block.timestamp + 1 days));

        uint64 now_ = uint64(block.timestamp);
        vm.expectRevert(abi.encodeWithSelector(CapitalCalls.DeadlineNotInFuture.selector, now_));
        fund.openCall(2_000, now_);
        vm.stopPrank();
    }

    function test_GetCall_RevertsForUnknownId() public {
        vm.expectRevert(abi.encodeWithSelector(CapitalCalls.UnknownCall.selector, 0));
        fund.getCall(0);
    }

    // ---------------------------------------------------------------------
    // Rounding
    // ---------------------------------------------------------------------

    /// @dev With a commitment of 1 base unit, three calls of 33.33% / 33.33% / 33.34%
    ///      must yield 0 + 0 + 1: never more than the commitment, and exactly the commitment at 100%.
    function test_Rounding_TinyCommitmentSumsExactly() public {
        vm.prank(manager);
        fund.setCommitment(alice, 1);

        uint256 a = _openCall(3_333);
        uint256 b = _openCall(3_333);
        uint256 c = _openCall(3_334);

        assertEq(fund.amountDue(a, alice), 0);
        assertEq(fund.amountDue(b, alice), 0);
        assertEq(fund.amountDue(c, alice), 1);
    }

    /// @dev For any commitment split into two calls totalling 100%, the amounts due add up to C.
    function testFuzz_Rounding_FullCallSumsToCommitment(uint256 commitment, uint256 firstBps) public {
        commitment = bound(commitment, 1, type(uint128).max);
        firstBps = bound(firstBps, 1, 9_999);

        vm.prank(manager);
        fund.setCommitment(alice, commitment);
        uint256 first = _openCall(firstBps);
        uint256 second = _openCall(10_000 - firstBps);

        assertEq(fund.amountDue(first, alice) + fund.amountDue(second, alice), commitment);
        assertEq(fund.totalCalledFor(alice), commitment);
    }

    // ---------------------------------------------------------------------
    // Payments
    // ---------------------------------------------------------------------

    function test_Pay_HappyPathTwoInvestors() public {
        _registerTwoInvestors();
        uint256 callId = _openCall(2_000);
        _fundAndApprove(alice, 20_000 * UNIT);
        _fundAndApprove(bob, 10_000 * UNIT);

        vm.expectEmit(true, true, false, true, address(fund));
        emit CapitalCalls.PaymentReceived(callId, alice, 20_000 * UNIT, 20_000 * UNIT);
        _pay(alice, callId, 20_000 * UNIT);
        _pay(bob, callId, 10_000 * UNIT);

        assertEq(fund.paidAmount(callId, alice), 20_000 * UNIT);
        assertEq(fund.paidAmount(callId, bob), 10_000 * UNIT);
        assertEq(fund.outstanding(callId, alice), 0);
        assertEq(fund.outstanding(callId, bob), 0);
        assertEq(fund.totalPaid(), 30_000 * UNIT);
        assertEq(token.balanceOf(address(fund)), 30_000 * UNIT);
        assertEq(token.balanceOf(alice), 0);
    }

    function test_Pay_PartialPaymentsAccumulate() public {
        _registerTwoInvestors();
        uint256 callId = _openCall(2_000);
        _fundAndApprove(alice, 20_000 * UNIT);

        _pay(alice, callId, 5_000 * UNIT);
        assertEq(fund.outstanding(callId, alice), 15_000 * UNIT);

        vm.expectEmit(true, true, false, true, address(fund));
        emit CapitalCalls.PaymentReceived(callId, alice, 15_000 * UNIT, 20_000 * UNIT);
        _pay(alice, callId, 15_000 * UNIT);

        assertEq(fund.paidAmount(callId, alice), 20_000 * UNIT);
        assertEq(fund.outstanding(callId, alice), 0);
    }

    function test_Pay_AllowedExactlyAtDeadline() public {
        _registerTwoInvestors();
        uint256 callId = _openCall(2_000);
        _fundAndApprove(bob, 10_000 * UNIT);

        vm.warp(fund.getCall(callId).deadline);
        _pay(bob, callId, 10_000 * UNIT);
        assertEq(fund.outstanding(callId, bob), 0);
    }

    function test_Pay_RevertsAfterDeadline_DebtStaysQueryable() public {
        _registerTwoInvestors();
        uint256 callId = _openCall(2_000);
        _fundAndApprove(bob, 10_000 * UNIT);
        uint64 deadline = fund.getCall(callId).deadline;

        vm.warp(uint256(deadline) + 1);
        vm.prank(bob);
        vm.expectRevert(abi.encodeWithSelector(CapitalCalls.CallExpired.selector, callId, deadline));
        fund.pay(callId, 10_000 * UNIT);

        assertEq(fund.outstanding(callId, bob), 10_000 * UNIT);
    }

    function test_Pay_RevertsForNonInvestor() public {
        _registerTwoInvestors();
        uint256 callId = _openCall(2_000);
        _fundAndApprove(outsider, UNIT);

        vm.prank(outsider);
        vm.expectRevert(abi.encodeWithSelector(CapitalCalls.NotInvestor.selector, outsider));
        fund.pay(callId, UNIT);
    }

    function test_Pay_RevertsWhenExceedingOutstanding() public {
        _registerTwoInvestors();
        uint256 callId = _openCall(2_000);
        _fundAndApprove(alice, 30_000 * UNIT);

        vm.prank(alice);
        vm.expectRevert(
            abi.encodeWithSelector(CapitalCalls.AmountExceedsOutstanding.selector, 20_000 * UNIT, 20_000 * UNIT + 1)
        );
        fund.pay(callId, 20_000 * UNIT + 1);
    }

    function test_Pay_RevertsWhenAlreadyFullyPaid() public {
        _registerTwoInvestors();
        uint256 callId = _openCall(2_000);
        _fundAndApprove(alice, 40_000 * UNIT);
        _pay(alice, callId, 20_000 * UNIT);

        vm.prank(alice);
        vm.expectRevert(abi.encodeWithSelector(CapitalCalls.AmountExceedsOutstanding.selector, 0, 1));
        fund.pay(callId, 1);
    }

    function test_Pay_RevertsOnZeroAmount() public {
        _registerTwoInvestors();
        uint256 callId = _openCall(2_000);

        vm.prank(alice);
        vm.expectRevert(CapitalCalls.ZeroAmount.selector);
        fund.pay(callId, 0);
    }

    function test_Pay_RevertsForUnknownCall() public {
        _registerTwoInvestors();

        vm.prank(alice);
        vm.expectRevert(abi.encodeWithSelector(CapitalCalls.UnknownCall.selector, 0));
        fund.pay(0, UNIT);
    }

    function test_Pay_RevertsWithoutApproval() public {
        _registerTwoInvestors();
        uint256 callId = _openCall(2_000);
        vm.prank(manager);
        token.mint(alice, 20_000 * UNIT);

        vm.prank(alice);
        vm.expectRevert(
            abi.encodeWithSelector(
                IERC20Errors.ERC20InsufficientAllowance.selector, address(fund), 0, 20_000 * UNIT
            )
        );
        fund.pay(callId, 20_000 * UNIT);

        assertEq(fund.paidAmount(callId, alice), 0);
        assertEq(fund.totalPaid(), 0);
    }

    function test_Pay_EachCallIsAccountedSeparately() public {
        _registerTwoInvestors();
        uint256 first = _openCall(2_000);
        uint256 second = _openCall(3_000);
        _fundAndApprove(alice, 50_000 * UNIT);

        _pay(alice, second, 30_000 * UNIT);
        assertEq(fund.outstanding(first, alice), 20_000 * UNIT);
        assertEq(fund.outstanding(second, alice), 0);

        _pay(alice, first, 20_000 * UNIT);
        assertEq(fund.totalPaid(), 50_000 * UNIT);
    }

    /// @dev Direct transfers to the contract are not payments: they create an unrecorded surplus.
    function test_Pay_DirectTransferIsNotRecordedAsPayment() public {
        _registerTwoInvestors();
        uint256 callId = _openCall(2_000);
        _fundAndApprove(alice, 25_000 * UNIT);

        _pay(alice, callId, 20_000 * UNIT);
        vm.prank(alice);
        token.transfer(address(fund), 5_000 * UNIT);

        assertEq(fund.totalPaid(), 20_000 * UNIT);
        assertEq(token.balanceOf(address(fund)), 25_000 * UNIT);
        assertGe(token.balanceOf(address(fund)), fund.totalPaid());
    }

    /// @dev Two arbitrary partial payments never push the paid amount above what is due.
    function testFuzz_Pay_PartialPaymentsNeverExceedDue(uint256 first, uint256 second) public {
        _registerTwoInvestors();
        uint256 callId = _openCall(2_000);
        uint256 due = fund.amountDue(callId, alice);
        _fundAndApprove(alice, due);

        first = bound(first, 1, due);
        _pay(alice, callId, first);

        uint256 remaining = due - first;
        second = bound(second, 1, due);
        if (second > remaining) {
            vm.prank(alice);
            vm.expectRevert(
                abi.encodeWithSelector(CapitalCalls.AmountExceedsOutstanding.selector, remaining, second)
            );
            fund.pay(callId, second);
        } else {
            _pay(alice, callId, second);
        }

        assertLe(fund.paidAmount(callId, alice), due);
        assertEq(fund.outstanding(callId, alice), due - fund.paidAmount(callId, alice));
        assertEq(token.balanceOf(address(fund)), fund.totalPaid());
    }

    // ---------------------------------------------------------------------
    // Withdrawals
    // ---------------------------------------------------------------------

    /// @dev Opens a 20% call and has alice pay her 20,000 MockUSD in full.
    function _openCallPaidByAlice() private returns (uint256 callId) {
        _registerTwoInvestors();
        callId = _openCall(2_000);
        _fundAndApprove(alice, 20_000 * UNIT);
        _pay(alice, callId, 20_000 * UNIT);
    }

    function _withdraw(uint256 amount) private {
        vm.prank(manager);
        fund.withdraw(amount);
    }

    function test_Withdraw_SendsToTreasuryAndEmits() public {
        uint256 callId = _openCallPaidByAlice();
        assertEq(fund.withdrawable(), 20_000 * UNIT);

        vm.expectEmit(true, false, false, true, address(fund));
        emit CapitalCalls.Withdrawn(treasury, 20_000 * UNIT, 20_000 * UNIT);
        _withdraw(20_000 * UNIT);

        assertEq(token.balanceOf(treasury), 20_000 * UNIT);
        assertEq(token.balanceOf(address(fund)), 0);
        assertEq(fund.totalWithdrawn(), 20_000 * UNIT);
        assertEq(fund.withdrawable(), 0);
        // Withdrawing does not alter the payment records.
        assertEq(fund.totalPaid(), 20_000 * UNIT);
        assertEq(fund.paidAmount(callId, alice), 20_000 * UNIT);
    }

    function test_Withdraw_PartialThenAfterNewPayment() public {
        uint256 callId = _openCallPaidByAlice();
        _withdraw(5_000 * UNIT);
        assertEq(fund.withdrawable(), 15_000 * UNIT);

        _fundAndApprove(bob, 10_000 * UNIT);
        _pay(bob, callId, 10_000 * UNIT);
        assertEq(fund.withdrawable(), 25_000 * UNIT);

        _withdraw(25_000 * UNIT);
        assertEq(token.balanceOf(treasury), 30_000 * UNIT);
        assertEq(fund.totalWithdrawn(), 30_000 * UNIT);
    }

    function test_Withdraw_RevertsForNonOwner() public {
        _openCallPaidByAlice();

        // Neither an investor nor the treasury itself can trigger a withdrawal.
        address[3] memory callers = [outsider, alice, treasury];
        for (uint256 i = 0; i < callers.length; i++) {
            vm.prank(callers[i]);
            vm.expectRevert(abi.encodeWithSelector(Ownable.OwnableUnauthorizedAccount.selector, callers[i]));
            fund.withdraw(UNIT);
        }
    }

    function test_Withdraw_RevertsOnZeroAmount() public {
        _openCallPaidByAlice();

        vm.prank(manager);
        vm.expectRevert(CapitalCalls.ZeroAmount.selector);
        fund.withdraw(0);
    }

    function test_Withdraw_RevertsWhenExceedingWithdrawable() public {
        _openCallPaidByAlice();
        _withdraw(15_000 * UNIT);

        vm.prank(manager);
        vm.expectRevert(
            abi.encodeWithSelector(CapitalCalls.AmountExceedsWithdrawable.selector, 5_000 * UNIT, 5_000 * UNIT + 1)
        );
        fund.withdraw(5_000 * UNIT + 1);
    }

    function test_Withdraw_DirectTransferSurplusIsNotWithdrawable() public {
        _openCallPaidByAlice();
        vm.prank(manager);
        token.mint(address(fund), 5_000 * UNIT);

        _withdraw(20_000 * UNIT);

        vm.prank(manager);
        vm.expectRevert(abi.encodeWithSelector(CapitalCalls.AmountExceedsWithdrawable.selector, 0, 1));
        fund.withdraw(1);
        assertEq(token.balanceOf(address(fund)), 5_000 * UNIT);
    }
}
