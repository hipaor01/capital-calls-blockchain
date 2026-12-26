// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

import {IERC20} from "@openzeppelin/contracts/token/ERC20/IERC20.sol";
import {SafeERC20} from "@openzeppelin/contracts/token/ERC20/utils/SafeERC20.sol";
import {Ownable} from "@openzeppelin/contracts/access/Ownable.sol";
import {Math} from "@openzeppelin/contracts/utils/math/Math.sol";

/// @notice Registry of commitments and capital calls for the demo (testnet only).
/// @dev All amounts are in base units of `paymentToken`; percentages are in basis points.
///      Commitments are frozen when the first call is opened. That is why each investor's obligation
///      in a call is derived from the cumulative basis points before and after it, instead of being
///      stored per investor: it is fixed once the call opens and cannot be changed retroactively.
contract CapitalCalls is Ownable {
    using SafeERC20 for IERC20;

    uint256 public constant BPS_DENOMINATOR = 10_000;

    struct Call {
        uint256 cumulativeBpsBefore;
        uint256 cumulativeBpsAfter;
        uint64 deadline;
    }

    IERC20 public immutable paymentToken;
    address public immutable treasury;

    address[] private _investors;
    mapping(address investor => uint256 amount) public commitmentOf;
    uint256 public totalCommitted;

    Call[] private _calls;
    uint256 public calledBps;

    mapping(uint256 callId => mapping(address investor => uint256 amount)) public paidAmount;
    uint256 public totalPaid;
    uint256 public totalWithdrawn;

    event CommitmentSet(address indexed investor, uint256 amount);
    event CallOpened(uint256 indexed callId, uint256 bps, uint256 cumulativeBps, uint64 deadline);
    event PaymentReceived(uint256 indexed callId, address indexed investor, uint256 amount, uint256 paidInCall);
    event Withdrawn(address indexed treasury, uint256 amount, uint256 totalWithdrawn);

    error ZeroAddress();
    error ZeroAmount();
    error CommitmentsFrozen();
    error NoInvestors();
    error ZeroBps();
    error CallExceedsCommitments(uint256 calledBps, uint256 requestedBps);
    error DeadlineNotInFuture(uint64 deadline);
    error UnknownCall(uint256 callId);
    error CallExpired(uint256 callId, uint64 deadline);
    error NotInvestor(address account);
    error AmountExceedsOutstanding(uint256 outstanding, uint256 amount);
    error AmountExceedsWithdrawable(uint256 withdrawable, uint256 amount);

    constructor(address initialOwner, IERC20 paymentToken_, address treasury_) Ownable(initialOwner) {
        if (address(paymentToken_) == address(0) || treasury_ == address(0)) revert ZeroAddress();
        paymentToken = paymentToken_;
        treasury = treasury_;
    }

    // ---------------------------------------------------------------------
    // Commitments
    // ---------------------------------------------------------------------

    /// @notice Registers or corrects an investor's commitment. Only before the first call.
    /// @dev Mirrors an off-chain agreement: the manager's entry does not prove the investor's acceptance.
    function setCommitment(address investor, uint256 amount) external onlyOwner {
        if (_calls.length != 0) revert CommitmentsFrozen();
        if (investor == address(0)) revert ZeroAddress();
        if (amount == 0) revert ZeroAmount();

        uint256 previous = commitmentOf[investor];
        if (previous == 0) _investors.push(investor);
        totalCommitted = totalCommitted - previous + amount;
        commitmentOf[investor] = amount;

        emit CommitmentSet(investor, amount);
    }

    function investorCount() external view returns (uint256) {
        return _investors.length;
    }

    function investorAt(uint256 index) external view returns (address) {
        return _investors[index];
    }

    function isInvestor(address account) public view returns (bool) {
        return commitmentOf[account] != 0;
    }

    // ---------------------------------------------------------------------
    // Calls
    // ---------------------------------------------------------------------

    /// @notice Opens a call for `bps` basis points of each investor's original commitment.
    /// @return callId Sequential identifier (0, 1, 2...).
    function openCall(uint256 bps, uint64 deadline) external onlyOwner returns (uint256 callId) {
        if (_investors.length == 0) revert NoInvestors();
        if (bps == 0) revert ZeroBps();
        if (calledBps + bps > BPS_DENOMINATOR) revert CallExceedsCommitments(calledBps, bps);
        if (deadline <= block.timestamp) revert DeadlineNotInFuture(deadline);

        uint256 before = calledBps;
        calledBps = before + bps;
        callId = _calls.length;
        _calls.push(Call({cumulativeBpsBefore: before, cumulativeBpsAfter: calledBps, deadline: deadline}));

        emit CallOpened(callId, bps, calledBps, deadline);
    }

    function callCount() external view returns (uint256) {
        return _calls.length;
    }

    function getCall(uint256 callId) public view returns (Call memory) {
        if (callId >= _calls.length) revert UnknownCall(callId);
        return _calls[callId];
    }

    /// @notice Amount `investor` owes in `callId`: floor(C·B_after/10⁴) − floor(C·B_before/10⁴).
    /// @dev Returns 0 for addresses that are not investors.
    function amountDue(uint256 callId, address investor) public view returns (uint256) {
        Call memory c = getCall(callId);
        uint256 commitment = commitmentOf[investor];
        return _calledAmount(commitment, c.cumulativeBpsAfter) - _calledAmount(commitment, c.cumulativeBpsBefore);
    }

    /// @notice Total called from `investor` across all opened calls; never exceeds their commitment.
    function totalCalledFor(address investor) external view returns (uint256) {
        return _calledAmount(commitmentOf[investor], calledBps);
    }

    // ---------------------------------------------------------------------
    // Payments
    // ---------------------------------------------------------------------

    /// @notice Pays `amount` towards the caller's obligation in `callId`. Partial payments are allowed
    ///         up to the deadline (inclusive). The caller must first `approve` this contract on `paymentToken`.
    /// @dev Checks-effects-interactions: state is updated before the token transfer.
    function pay(uint256 callId, uint256 amount) external {
        Call memory c = getCall(callId);
        if (block.timestamp > c.deadline) revert CallExpired(callId, c.deadline);
        if (!isInvestor(msg.sender)) revert NotInvestor(msg.sender);
        if (amount == 0) revert ZeroAmount();

        uint256 remaining = outstanding(callId, msg.sender);
        if (amount > remaining) revert AmountExceedsOutstanding(remaining, amount);

        uint256 paidInCall = paidAmount[callId][msg.sender] + amount;
        paidAmount[callId][msg.sender] = paidInCall;
        totalPaid += amount;

        paymentToken.safeTransferFrom(msg.sender, address(this), amount);

        emit PaymentReceived(callId, msg.sender, amount, paidInCall);
    }

    /// @notice What `investor` still owes in `callId`. Stays queryable after the deadline.
    function outstanding(uint256 callId, address investor) public view returns (uint256) {
        return amountDue(callId, investor) - paidAmount[callId][investor];
    }

    // ---------------------------------------------------------------------
    // Withdrawals
    // ---------------------------------------------------------------------

    /// @notice Sends `amount` of the recorded payments to the fixed `treasury`. Partial withdrawals are allowed
    ///         at any time, including before a call's deadline.
    /// @dev Checks-effects-interactions: state is updated before the token transfer.
    function withdraw(uint256 amount) external onlyOwner {
        if (amount == 0) revert ZeroAmount();

        uint256 available = withdrawable();
        if (amount > available) revert AmountExceedsWithdrawable(available, amount);

        totalWithdrawn += amount;

        paymentToken.safeTransfer(treasury, amount);

        emit Withdrawn(treasury, amount, totalWithdrawn);
    }

    /// @notice Recorded payments not yet withdrawn. Tokens sent directly to the contract are not included
    ///         and cannot be withdrawn.
    function withdrawable() public view returns (uint256) {
        return totalPaid - totalWithdrawn;
    }

    // ---------------------------------------------------------------------
    // Internal helpers
    // ---------------------------------------------------------------------

    function _calledAmount(uint256 commitment, uint256 cumulativeBps) private pure returns (uint256) {
        return Math.mulDiv(commitment, cumulativeBps, BPS_DENOMINATOR);
    }
}
